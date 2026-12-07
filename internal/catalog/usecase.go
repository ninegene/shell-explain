package catalog

import (
	"fmt"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// UseCasePrefix starts the title of a use-case section: `### Use case: How do
// I create a Git repo?`. The rest of the title is the question.
const UseCasePrefix = "Use case: "

// MaxQuestion is the longest use-case question, in characters.
const MaxQuestion = 70

// warningPrefix starts the paragraph that warns about a destructive step.
const warningPrefix = "Warning:"

// UseCase is one authored task: a question, a short explanation, the commands
// that answer it in one code block, and an optional warning.
type UseCase struct {
	Question    string
	Explanation string
	Warning     string
	Code        string
}

// IsUseCase reports whether the section is a use case.
func (s Section) IsUseCase() bool { return strings.HasPrefix(s.Title, UseCasePrefix) }

// HasExamples reports whether the section lists examples or is a use case.
func (s Section) HasExamples() bool { return s.IsExamples() || s.IsUseCase() }

// Examples returns the section's examples in authored order. A use case is one
// example whose description is its question.
func (s Section) Examples() []Example {
	if s.IsUseCase() {
		u := ParseUseCase(s)
		return []Example{{Description: u.Question, Question: u.Question, Warning: u.Warning, Explanation: u.Explanation, Code: u.Code}}
	}
	if s.IsExamples() {
		return ParseExamples(s.Markdown)
	}
	return nil
}

// validateQuestion checks the question in a use-case title.
func validateQuestion(q string) error {
	switch {
	case q == "" || strings.TrimSpace(q) != q:
		return fmt.Errorf("use case needs a question without surrounding spaces")
	case !strings.HasSuffix(q, "?"):
		return fmt.Errorf("use case question must end with a question mark: %q", q)
	case len([]rune(q)) > MaxQuestion:
		return fmt.Errorf("use case question is longer than %d characters: %q", MaxQuestion, q)
	}
	for _, r := range q {
		if r < ' ' || r == 0x7f || r == '`' {
			return fmt.Errorf("use case question contains a control character or backtick: %q", q)
		}
	}
	return nil
}

// ParseUseCase reads a use-case section: prose paragraphs form the
// explanation, a paragraph starting "Warning:" is the warning, and the single
// code block is the code. Validation in Load guarantees exactly one block.
func ParseUseCase(s Section) UseCase {
	u := UseCase{Question: strings.TrimPrefix(s.Title, UseCasePrefix)}
	source := []byte(s.Markdown)
	doc := goldmark.New().Parser().Parse(text.NewReader(source))
	var prose []string
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n.(type) {
		case *ast.Paragraph, *ast.TextBlock:
			var raw strings.Builder
			for i := 0; i < n.Lines().Len(); i++ {
				segment := n.Lines().At(i)
				raw.Write(segment.Value(source))
			}
			p := strings.Join(strings.Fields(Plain(raw.String(), 1<<20)), " ")
			if rest, ok := strings.CutPrefix(p, warningPrefix); ok {
				u.Warning = strings.TrimSpace(rest)
			} else if p != "" {
				prose = append(prose, p)
			}
			return ast.WalkSkipChildren, nil
		case *ast.FencedCodeBlock:
			var code strings.Builder
			for i := 0; i < n.Lines().Len(); i++ {
				segment := n.Lines().At(i)
				code.Write(segment.Value(source))
			}
			u.Code = strings.TrimRight(code.String(), "\n")
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	u.Explanation = CleanDescription(strings.Join(prose, " "))
	return u
}
