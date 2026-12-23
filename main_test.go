package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	arabybot "github.com/arabybot/arabybot-go"
)

type phone struct {
	templates []arabybot.Template
	texts     []arabybot.Text
	refuse    string
}

func (p *phone) SendTemplate(_ context.Context, t arabybot.Template) (*arabybot.Sent, error) {
	if t.To == p.refuse {
		return nil, errors.New("refused")
	}
	p.templates = append(p.templates, t)

	return &arabybot.Sent{ID: 7, Status: "accepted"}, nil
}

func (p *phone) SendText(_ context.Context, t arabybot.Text) (*arabybot.Sent, error) {
	p.texts = append(p.texts, t)

	return &arabybot.Sent{ID: 8, Status: "queued"}, nil
}

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

var woodpecker = map[string]string{
	"CI": "woodpecker", "CI_REPO": "demo/shop", "CI_COMMIT_BRANCH": "main", "CI_COMMIT_SHA": "0123456789abcdef", "CI_PIPELINE_NUMBER": "42",
	"CI_COMMIT_MESSAGE": "Fix the cart\n\nLong story", "CI_COMMIT_AUTHOR": "sara", "CI_PIPELINE_URL": "https://ci.example.com/repos/1/pipeline/42", "CI_PIPELINE_STATUS": "failure",
}

func TestTellsEveryPhone(t *testing.T) {
	client, log := &phone{}, &bytes.Buffer{}
	s, err := read(env(map[string]string{"PLUGIN_KEY": "abk_x", "PLUGIN_TO": "+20 100 123 4567,00966501234567", "PLUGIN_TEMPLATE": "server_alert"}))
	if err != nil {
		t.Fatal(err)
	}
	if err := notify(context.Background(), client, s, detect(env(woodpecker)), log); err != nil {
		t.Fatal(err)
	}
	if len(client.templates) != 2 {
		t.Fatalf("%d messages", len(client.templates))
	}
	got := client.templates[0]
	want := []string{"[FAILED] demo/shop main", "Fix the cart (sara) https://ci.example.com/repos/1/pipeline/42"}
	if got.To != "201001234567" || got.Name != "server_alert" || got.Language != "en" || !reflect.DeepEqual(got.Variables, want) {
		t.Errorf("%+v", got)
	}
	if other := client.templates[1]; other.To != "966501234567" || other.Reference == got.Reference {
		t.Errorf("%+v", other)
	}
	if strings.Contains(log.String(), "201001234567") || !strings.Contains(log.String(), "2010…567: accepted as message 7") {
		t.Errorf("the log is wrong: %s", log)
	}
}

func TestAReferenceBelongsToOneRun(t *testing.T) {
	send := func(change map[string]string) string {
		client, values := &phone{}, map[string]string{}
		for name, value := range woodpecker {
			values[name] = value
		}
		for name, value := range change {
			values[name] = value
		}
		s := settings{To: []string{"201001234567"}, Template: "t", Variables: []string{"{title}"}}
		if err := notify(context.Background(), client, s, detect(env(values)), &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}

		return client.templates[0].Reference
	}
	first := send(nil)
	if send(nil) != first {
		t.Error("the same step wrote under two references")
	}
	if send(map[string]string{"CI_PIPELINE_URL": "https://ci.example.com/repos/1/pipeline/43"}) == first {
		t.Error("a new run has the reference of the last one")
	}
}

func TestATextAndItsWords(t *testing.T) {
	client := &phone{}
	s, err := read(env(map[string]string{"ARABYBOT_KEY": "abk_x", "ARABYBOT_TO": "201001234567", "ARABYBOT_TEXT": "{repo}@{commit} is {status}\n{number}", "ARABYBOT_STATUS": "success"}))
	if err != nil {
		t.Fatal(err)
	}
	if err := notify(context.Background(), client, s, detect(env(woodpecker)), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if client.texts[0].Body != "demo/shop@01234567 is PASSED\n42" {
		t.Errorf("%q", client.texts[0].Body)
	}

	s.Text = "{repository}"
	if err := notify(context.Background(), client, s, pipeline{}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "{repository} is not known: use {author}, {branch}") {
		t.Errorf("%v", err)
	}
}

func TestSaysWhenAPhoneIsMissed(t *testing.T) {
	client, log := &phone{refuse: "966501234567"}, &bytes.Buffer{}
	s := settings{To: []string{"966501234567", "201001234567"}, Template: "t"}
	if err := notify(context.Background(), client, s, pipeline{}, log); err == nil || err.Error() != "1 of 2 messages were not sent" {
		t.Errorf("%v", err)
	}
	if len(client.templates) != 1 {
		t.Error("the other phone was not told")
	}
}

func TestSettings(t *testing.T) {
	for name, c := range map[string]struct {
		values map[string]string
		want   string
	}{
		"no key":        {map[string]string{"PLUGIN_TO": "201001234567"}, "Developer tools"},
		"no phone":      {map[string]string{"PLUGIN_KEY": "abk_x"}, `"to" is missing`},
		"a local phone": {map[string]string{"PLUGIN_KEY": "abk_x", "PLUGIN_TO": "01001234567"}, "country code"},
		"both kinds":    {map[string]string{"PLUGIN_KEY": "abk_x", "PLUGIN_TO": "201001234567", "PLUGIN_TEXT": "a", "PLUGIN_TEMPLATE": "b"}, "not both"},
	} {
		if _, err := read(env(c.values)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for value, want := range map[string][]string{`["a, b","c"]`: {"a, b", "c"}, "a, b\nc\n": {"a, b", "c"}, "a, b": {"a", "b"}, "": nil} {
		if got := list(value); !reflect.DeepEqual(got, want) {
			t.Errorf("%q became %q", value, got)
		}
	}
}

func TestReadsEachSystem(t *testing.T) {
	event := filepath.Join(t.TempDir(), "event.json")
	if err := os.WriteFile(event, []byte(`{"head_commit":{"message":"Fix\nmore"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		values map[string]string
		title  string
		want   string
	}{
		"github": {map[string]string{
			"GITHUB_ACTIONS": "true", "GITHUB_SERVER_URL": "https://github.com", "GITHUB_REPOSITORY": "demo/shop", "GITHUB_RUN_ID": "9", "GITHUB_RUN_ATTEMPT": "1",
			"GITHUB_REF_NAME": "main", "GITHUB_ACTOR": "sara", "GITHUB_EVENT_PATH": event,
		}, "[FINISHED] demo/shop main", "Fix (sara) https://github.com/demo/shop/actions/runs/9"},
		"drone": {map[string]string{
			"DRONE": "true", "DRONE_REPO": "demo/shop", "DRONE_TAG": "v1", "DRONE_COMMIT_MESSAGE": "Fix", "DRONE_COMMIT_AUTHOR": "sara", "DRONE_BUILD_LINK": "https://d/1", "DRONE_BUILD_STATUS": "success",
		}, "[PASSED] demo/shop v1", "Fix (sara) https://d/1"},
		"gitlab": {map[string]string{
			"GITLAB_CI": "true", "CI_PROJECT_PATH": "demo/shop", "CI_COMMIT_REF_NAME": "main", "CI_COMMIT_MESSAGE": "Fix", "CI_COMMIT_AUTHOR": "Sara <sara@example.com>", "CI_PIPELINE_URL": "https://g/1", "CI_JOB_STATUS": "canceled",
		}, "[CANCELLED] demo/shop main", "Fix (Sara) https://g/1"},
	} {
		values := detect(env(c.values)).values()
		if values["title"] != c.title || values["details"] != c.want {
			t.Errorf("%s: %q, %q", name, values["title"], values["details"])
		}
	}
}

func TestLongWordsAreCut(t *testing.T) {
	p := pipeline{Message: strings.Repeat("م", 900), Link: "https://ci.example.com/42"}
	if details := p.values()["details"]; len([]rune(details)) != valueMax || !strings.HasSuffix(details, "… https://ci.example.com/42") {
		t.Errorf("%d: %s", len([]rune(details)), details)
	}
	if line(" a\n\tb  c ") != "a b c" || line("\n") != "-" {
		t.Error("a variable holds a line break or nothing")
	}
}
