package catalog

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// Quiz limits for the "Check yourself" section of a guide.
const (
	MinQuizQuestions = 3
	MaxQuizQuestions = 5
	MinQuizOptions   = 3
	MaxQuizOptions   = 4
)

// QuizOption is one answer to a question; HTML is its inline rendering.
type QuizOption struct {
	Text    string `json:"text"`
	HTML    string `json:"html"`
	Correct bool   `json:"correct"`
}

// QuizQuestion is one multiple-choice question with exactly one correct
// option and a sentence that explains it.
type QuizQuestion struct {
	Prompt     string       `json:"prompt"`
	PromptHTML string       `json:"prompt_html"`
	Options    []QuizOption `json:"options"`
	Why        string       `json:"why"`
	WhyHTML    string       `json:"why_html"`
}

var (
	quizQuestionLine = regexp.MustCompile(`^(\d+)\. (\S.*)$`)
	quizOptionLine   = regexp.MustCompile(`^   - \[([ x])\] (\S.*)$`)
	quizWhyLine      = regexp.MustCompile(`^   Why: (\S.*)$`)
	inlineCode       = regexp.MustCompile("`([^`]+)`")
)

// inlineHTML renders plain text with `code` spans; nothing else is allowed.
func inlineHTML(s string) (string, error) {
	if strings.ContainsAny(strings.ReplaceAll(inlineCode.ReplaceAllString(s, ""), "`", "\x00"), "\x00") {
		return "", fmt.Errorf("unbalanced backtick in %q", s)
	}
	var b strings.Builder
	last := 0
	for _, m := range inlineCode.FindAllStringSubmatchIndex(s, -1) {
		b.WriteString(html.EscapeString(s[last:m[0]]))
		b.WriteString("<code>" + html.EscapeString(s[m[2]:m[3]]) + "</code>")
		last = m[1]
	}
	b.WriteString(html.EscapeString(s[last:]))
	return b.String(), nil
}

// plainInline removes the backticks of code spans.
func plainInline(s string) string { return strings.ReplaceAll(s, "`", "") }

// ParseQuiz reads the multiple-choice form of the "Check yourself" section:
//
//  1. Question?
//     - [x] The right answer.
//     - [ ] A wrong answer.
//     Why: One sentence that explains the right answer.
func ParseQuiz(markdown string) ([]QuizQuestion, error) {
	var out []QuizQuestion
	var cur *QuizQuestion
	finish := func() error {
		if cur == nil {
			return nil
		}
		q := *cur
		if len(q.Options) < MinQuizOptions || len(q.Options) > MaxQuizOptions {
			return fmt.Errorf("question %d needs %d to %d options", len(out)+1, MinQuizOptions, MaxQuizOptions)
		}
		correct := 0
		seen := map[string]bool{}
		for _, o := range q.Options {
			if o.Correct {
				correct++
			}
			if seen[o.Text] {
				return fmt.Errorf("question %d repeats the option %q", len(out)+1, o.Text)
			}
			seen[o.Text] = true
		}
		if correct != 1 {
			return fmt.Errorf("question %d needs exactly one correct option, has %d", len(out)+1, correct)
		}
		if q.Why == "" {
			return fmt.Errorf("question %d needs a Why: line", len(out)+1)
		}
		out = append(out, q)
		cur = nil
		return nil
	}
	for _, line := range strings.Split(strings.TrimRight(markdown, "\n"), "\n") {
		switch {
		case line == "":
		case quizQuestionLine.MatchString(line):
			if err := finish(); err != nil {
				return nil, err
			}
			m := quizQuestionLine.FindStringSubmatch(line)
			if m[1] != fmt.Sprint(len(out)+1) {
				return nil, fmt.Errorf("question numbers must count 1, 2, 3 ...: found %s", m[1])
			}
			h, err := inlineHTML(m[2])
			if err != nil {
				return nil, err
			}
			cur = &QuizQuestion{Prompt: plainInline(m[2]), PromptHTML: h}
		case cur != nil && quizOptionLine.MatchString(line):
			if cur.Why != "" {
				return nil, fmt.Errorf("question %d: Why: must come after the options", len(out)+1)
			}
			m := quizOptionLine.FindStringSubmatch(line)
			h, err := inlineHTML(m[2])
			if err != nil {
				return nil, err
			}
			cur.Options = append(cur.Options, QuizOption{Text: plainInline(m[2]), HTML: h, Correct: m[1] == "x"})
		case cur != nil && quizWhyLine.MatchString(line):
			m := quizWhyLine.FindStringSubmatch(line)
			if cur.Why != "" {
				return nil, fmt.Errorf("question %d has two Why: lines", len(out)+1)
			}
			h, err := inlineHTML(m[1])
			if err != nil {
				return nil, err
			}
			cur.Why, cur.WhyHTML = plainInline(m[1]), h
		default:
			return nil, fmt.Errorf("unexpected line in the quiz: %q", line)
		}
	}
	if err := finish(); err != nil {
		return nil, err
	}
	if len(out) < MinQuizQuestions || len(out) > MaxQuizQuestions {
		return nil, fmt.Errorf("a quiz needs %d to %d questions, has %d", MinQuizQuestions, MaxQuizQuestions, len(out))
	}
	return out, nil
}

// Correct returns the text of the question's correct option.
func (q QuizQuestion) Correct() string {
	for _, o := range q.Options {
		if o.Correct {
			return o.Text
		}
	}
	return ""
}

// QuizMarkdown writes the quiz as the numbered question and answer list the
// CLI shows: the wrong options are only for the web quiz.
func QuizMarkdown(quiz []QuizQuestion) string {
	var b strings.Builder
	for i, q := range quiz {
		fmt.Fprintf(&b, "%d. %s Answer: %s %s\n", i+1, q.Prompt, q.Correct(), q.Why)
	}
	return b.String()
}

// quizFallbackHTML is the quiz without scripting: each question with its answer.
func quizFallbackHTML(quiz []QuizQuestion) string {
	var b strings.Builder
	b.WriteString("<ol>\n")
	for _, q := range quiz {
		var ans string
		for _, o := range q.Options {
			if o.Correct {
				ans = o.HTML
			}
		}
		fmt.Fprintf(&b, "<li>%s <strong>Answer:</strong> %s %s</li>\n", q.PromptHTML, ans, q.WhyHTML)
	}
	b.WriteString("</ol>\n")
	return b.String()
}
