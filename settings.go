package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type settings struct {
	Key       string
	To        []string
	Template  string
	Language  string
	Variables []string
	Text      string
	From      string
	Status    string
}

var number = regexp.MustCompile(`^[1-9][0-9]{7,14}$`)

// read takes each setting from the name the CI system gives it: PLUGIN_KEY in Woodpecker and Drone, INPUT_KEY in a
// GitHub action, ARABYBOT_KEY anywhere else.
func read(env func(string) string) (settings, error) {
	get := func(name string) string {
		for _, prefix := range []string{"PLUGIN_", "INPUT_", "ARABYBOT_"} {
			if value := strings.TrimSpace(env(prefix + name)); value != "" {
				return value
			}
		}

		return ""
	}

	s := settings{
		Key: get("KEY"), Template: get("TEMPLATE"), Language: get("LANGUAGE"), Text: get("TEXT"), From: get("FROM"),
		Status: get("STATUS"), Variables: list(get("VARIABLES")),
	}
	if !strings.HasPrefix(s.Key, "abk_") {
		return s, errors.New(`the setting "key" is missing: create a send key under Developer tools in the ArabyBot dashboard, it starts with "abk_"`)
	}
	for _, phone := range list(get("TO")) {
		phone = strings.TrimPrefix(strings.TrimPrefix(strings.NewReplacer(" ", "", "-", "").Replace(phone), "+"), "00")
		if !number.MatchString(phone) {
			return s, fmt.Errorf("%q is not a phone with its country code, such as 201001234567", hide(phone))
		}
		s.To = append(s.To, phone)
	}
	if len(s.To) == 0 {
		return s, errors.New(`the setting "to" is missing: the phones to write to, with their country codes`)
	}
	if s.Template != "" && s.Text != "" {
		return s, errors.New(`set "template" or "text", not both`)
	}
	if s.Language == "" {
		s.Language = "en"
	}
	if s.Variables == nil {
		s.Variables = []string{"{title}", "{details}"}
	}
	if s.Text == "" {
		s.Text = "{title}\n\n{details}"
	}

	return s, nil
}

// list reads a JSON list, one value a line, or "a, b". Woodpecker joins a plain list with commas.
func list(value string) []string {
	var items []string
	if strings.HasPrefix(value, "[") && json.Unmarshal([]byte(value), &items) == nil {
		return items
	}
	separator := ","
	if strings.Contains(value, "\n") {
		separator = "\n"
	}
	for _, item := range strings.Split(value, separator) {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}

	return items
}
