package catalog

import (
	"strings"
	"testing"

	"github.com/ninegene/shell-explain/content"
)

func TestParseUseCase(t *testing.T) {
	s := Section{Title: "Use case: How do I undo my edits?", Markdown: "Put the file back.\n\nWarning: this discards your edits.\n\n```sh\ngit restore a.txt\n```\n"}
	u := ParseUseCase(s)
	if u.Question != "How do I undo my edits?" || u.Explanation != "Put the file back." ||
		u.Warning != "this discards your edits." || u.Code != "git restore a.txt" {
		t.Fatalf("unexpected use case: %+v", u)
	}
	ex := s.Examples()
	if len(ex) != 1 || ex[0].Description != u.Question || ex[0].Question != u.Question || ex[0].Code != u.Code {
		t.Fatalf("a use case is one example described by its question: %+v", ex)
	}
}

func TestInvalidUseCases(t *testing.T) {
	raw, err := content.Files.ReadFile("en/git.md")
	if err != nil {
		t.Fatal(err)
	}
	valid := string(raw)
	const q = "### Use case: How do I create a Git repo?"
	if !strings.Contains(valid, q) {
		t.Fatal("the git page lost its first use case")
	}
	tests := map[string]string{
		"no question mark": strings.Replace(valid, q, "### Use case: Create a Git repo", 1),
		"empty question":   strings.Replace(valid, q, "### Use case: ", 1),
		"long question":    strings.Replace(valid, q, "### Use case: "+strings.Repeat("How do I create a repo? ", 4)+"?", 1),
		"duplicate":        strings.Replace(valid, "### Use case: How do I clone a repo over HTTPS?", q, 1),
		"two code blocks":  strings.Replace(valid, "```sh\ngit status\n```", "```sh\ngit status\n```\n\n```sh\ngit status -s\n```", 1),
		"no code block":    strings.Replace(valid, "```sh\ngit status\n```", "Run git status.", 1),
	}
	for name, s := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(s)); err == nil {
				t.Fatal("invalid use case accepted")
			}
		})
	}
}

func TestSearchFindsUseCaseByQuestion(t *testing.T) {
	c, err := Load(content.Files)
	if err != nil {
		t.Fatal(err)
	}
	hits := c.FuzzyExamples("git undo last commit", 5)
	if len(hits) == 0 || hits[0].Question == "" || hits[0].Description != hits[0].Question {
		t.Fatalf("a use case should lead a search by its question: %+v", hits)
	}
	if !strings.Contains(strings.ToLower(hits[0].Question), "commit") {
		t.Errorf("unexpected top hit %q", hits[0].Question)
	}
}
