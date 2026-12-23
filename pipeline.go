package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

const (
	// WhatsApp's own limits are 4096 characters for a text and 1024 for a template's whole body, variables included.
	textMax  = 4000
	valueMax = 600
	titleMax = 120
)

// pipeline is what the CI system says about the run.
type pipeline struct {
	Run     string // the same for every step of one run, and for nothing else
	Repo    string
	Branch  string
	Commit  string
	Message string
	Author  string
	Link    string
	Number  string
	Status  string
}

// detect reads the variables of GitHub Actions, Drone, Woodpecker or GitLab CI.
func detect(env func(string) string) pipeline {
	switch {
	case env("GITHUB_ACTIONS") == "true":
		link := env("GITHUB_SERVER_URL") + "/" + env("GITHUB_REPOSITORY") + "/actions/runs/" + env("GITHUB_RUN_ID")
		p := pipeline{
			Run: link + "#" + env("GITHUB_RUN_ATTEMPT"), Repo: env("GITHUB_REPOSITORY"), Branch: env("GITHUB_REF_NAME"),
			Commit: env("GITHUB_SHA"), Author: env("GITHUB_ACTOR"), Link: link, Number: env("GITHUB_RUN_NUMBER"),
		}
		p.Message = github(env("GITHUB_EVENT_PATH"))

		return p
	case env("DRONE") == "true":
		return pipeline{
			Run: env("DRONE_BUILD_LINK"), Repo: env("DRONE_REPO"), Branch: either(env("DRONE_TAG"), env("DRONE_BRANCH")),
			Commit: env("DRONE_COMMIT_SHA"), Message: env("DRONE_COMMIT_MESSAGE"), Author: env("DRONE_COMMIT_AUTHOR"),
			Link: env("DRONE_BUILD_LINK"), Number: env("DRONE_BUILD_NUMBER"), Status: env("DRONE_BUILD_STATUS"),
		}
	case env("GITLAB_CI") == "true":
		return pipeline{
			Run: env("CI_PIPELINE_URL") + "#" + env("CI_JOB_ID"), Repo: env("CI_PROJECT_PATH"), Branch: env("CI_COMMIT_REF_NAME"),
			Commit: env("CI_COMMIT_SHA"), Message: env("CI_COMMIT_MESSAGE"), Author: env("CI_COMMIT_AUTHOR"),
			Link: env("CI_PIPELINE_URL"), Number: env("CI_PIPELINE_IID"), Status: env("CI_JOB_STATUS"),
		}
	default:
		return pipeline{
			Run: either(env("CI_PIPELINE_URL"), env("CI_REPO")+"#"+env("CI_PIPELINE_NUMBER")), Repo: env("CI_REPO"),
			Branch: either(env("CI_COMMIT_TAG"), env("CI_COMMIT_BRANCH")), Commit: env("CI_COMMIT_SHA"),
			Message: env("CI_COMMIT_MESSAGE"), Author: env("CI_COMMIT_AUTHOR"), Link: env("CI_PIPELINE_URL"),
			Number: env("CI_PIPELINE_NUMBER"), Status: env("CI_PIPELINE_STATUS"),
		}
	}
}

// github finds the commit's message, or the pull request's title, in the event that started the run.
func github(path string) string {
	text, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var event struct {
		Head struct {
			Message string `json:"message"`
		} `json:"head_commit"`
		Pull struct {
			Title string `json:"title"`
		} `json:"pull_request"`
	}
	_ = json.Unmarshal(text, &event)

	return either(event.Head.Message, event.Pull.Title)
}

var address = regexp.MustCompile(`\s*<[^>]*>`)

// values are the words a message can hold.
func (p pipeline) values() map[string]string {
	commit := p.Commit
	if len(commit) > 8 {
		commit = commit[:8]
	}
	subject := strings.TrimSpace(strings.SplitN(strings.TrimSpace(p.Message), "\n", 2)[0])
	author := address.ReplaceAllString(p.Author, "")
	status := map[string]string{"success": "PASSED", "failure": "FAILED", "failed": "FAILED", "cancelled": "CANCELLED", "canceled": "CANCELLED", "killed": "CANCELLED"}[strings.ToLower(p.Status)]
	status = either(status, strings.ToUpper(p.Status), "FINISHED")

	details := subject
	if author != "" {
		details = strings.TrimSpace(details + " (" + author + ")")
	}
	if p.Link != "" {
		// the link stays whole when a long commit message has to be cut
		details = strings.TrimSpace(cut(details, valueMax-len([]rune(p.Link))-1) + " " + p.Link)
	}

	return map[string]string{
		"title": cut(strings.TrimSpace("["+status+"] "+p.Repo+" "+p.Branch), titleMax), "details": details, "status": status, "repo": p.Repo,
		"branch": p.Branch, "commit": commit, "message": subject, "author": author, "link": p.Link, "number": p.Number,
	}
}

var word = regexp.MustCompile(`\{([a-z]+)\}`)

// fill puts the words in. A word that does not exist is a mistake in the pipeline's file, so it is said and not sent.
func fill(text string, values map[string]string) (string, error) {
	unknown := ""
	text = word.ReplaceAllStringFunc(text, func(match string) string {
		value, known := values[match[1:len(match)-1]]
		if !known {
			unknown = match
		}

		return value
	})
	if unknown != "" {
		names := make([]string, 0, len(values))
		for name := range values {
			names = append(names, "{"+name+"}")
		}
		sort.Strings(names)

		return "", fmt.Errorf("%s is not known: use %s", unknown, strings.Join(names, ", "))
	}

	return text, nil
}

// line makes a template's variable: WhatsApp refuses an empty one, and line breaks inside it.
func line(value string) string {
	return cut(either(strings.Join(strings.Fields(value), " "), "-"), valueMax)
}

func cut(s string, max int) string {
	letters := []rune(s)
	if len(letters) <= max {
		return s
	}
	if max < 1 {
		return ""
	}

	return strings.TrimSpace(string(letters[:max-1])) + "…"
}

func either(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}

	return ""
}
