// Command ci-whatsapp tells people on WhatsApp how a CI pipeline ended. It runs as a GitHub action, as a Woodpecker or
// Drone plugin, in GitLab CI, and as a plain command.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	arabybot "github.com/arabybot/arabybot-go"
)

type sender interface {
	SendTemplate(context.Context, arabybot.Template) (*arabybot.Sent, error)
	SendText(context.Context, arabybot.Text) (*arabybot.Sent, error)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	s, err := read(os.Getenv)
	if err == nil {
		err = notify(ctx, arabybot.New(s.Key), s, detect(os.Getenv), os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ci-whatsapp:", err)
		os.Exit(1)
	}
}

// notify writes to every phone, and fails when one of them could not be reached.
func notify(ctx context.Context, client sender, s settings, p pipeline, log io.Writer) error {
	if s.Status != "" {
		p.Status = s.Status
	}
	values := p.values()
	var variables []string
	var text string
	var err error
	if s.Template == "" {
		text, err = fill(s.Text, values)
	} else {
		for _, variable := range s.Variables {
			var value string
			if value, err = fill(variable, values); err != nil {
				break
			}
			variables = append(variables, line(value))
		}
	}
	if err != nil {
		return err
	}

	failed := 0
	for _, phone := range s.To {
		// the same step of the same run never writes twice, and a new run always does
		reference := reference(p.Run, p.Status, s.Template, strings.Join(variables, "\x00"), text, phone)
		var sent *arabybot.Sent
		if s.Template == "" {
			sent, err = client.SendText(ctx, arabybot.Text{To: phone, Body: cut(text, textMax), From: s.From, Reference: reference})
		} else {
			sent, err = client.SendTemplate(ctx, arabybot.Template{
				To: phone, Name: s.Template, Language: s.Language, Variables: variables, From: s.From, Reference: reference,
			})
		}
		switch {
		case err != nil:
			failed++
			fmt.Fprintf(log, "%s: not sent: %v\n", hide(phone), err)
		case sent.Uncertain:
			fmt.Fprintf(log, "%s: WhatsApp did not confirm message %d, it may have arrived\n", hide(phone), sent.ID)
		case sent.Duplicate:
			fmt.Fprintf(log, "%s: this step wrote already, as message %d\n", hide(phone), sent.ID)
		default:
			fmt.Fprintf(log, "%s: %s as message %d\n", hide(phone), sent.Status, sent.ID)
		}
	}
	if failed > 0 {
		return errors.New(plural(failed, len(s.To)))
	}

	return nil
}

func plural(failed, all int) string {
	if all == 1 {
		return "the message was not sent"
	}

	return fmt.Sprintf("%d of %d messages were not sent", failed, all)
}

func reference(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))

	return "ci-" + hex.EncodeToString(sum[:16])
}

// hide keeps a phone recognisable in a log that others may read, without writing it out.
func hide(phone string) string {
	if len(phone) < 8 {
		return "…"
	}

	return phone[:4] + "…" + phone[len(phone)-3:]
}
