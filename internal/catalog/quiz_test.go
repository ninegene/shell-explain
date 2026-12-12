package catalog

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/ninegene/shell-explain/content"
)

const sampleQuiz = `1. What does zero mean?
   - [x] Success.
   - [ ] Failure.
   - [ ] Nothing printed.
   Why: Zero is success.
2. Where is it kept?
   - [ ] In ` + "`PATH`" + `.
   - [x] In ` + "`$?`" + `.
   - [ ] In a file.
   - [ ] Nowhere.
   Why: The shell keeps it in ` + "`$?`" + `.
3. What does ` + "`||`" + ` do?
   - [ ] Always runs the next command.
   - [ ] Runs it only after success.
   - [x] Runs it only after failure.
   Why: It runs the next command only when the last one failed.
`

func TestParseQuiz(t *testing.T) {
	quiz, err := ParseQuiz(sampleQuiz)
	if err != nil {
		t.Fatal(err)
	}
	if len(quiz) != 3 || quiz[1].Correct() != "In $?." || len(quiz[1].Options) != 4 {
		t.Fatalf("unexpected quiz: %+v", quiz)
	}
	if !strings.Contains(quiz[1].Options[1].HTML, "<code>$?</code>") {
		t.Fatalf("code span not rendered: %s", quiz[1].Options[1].HTML)
	}
	md := QuizMarkdown(quiz)
	if !strings.HasPrefix(md, "1. What does zero mean? Answer: Success. Zero is success.\n") {
		t.Fatalf("CLI markdown: %q", md)
	}
}

func TestInvalidQuizzes(t *testing.T) {
	cases := map[string]string{
		"no correct option":   strings.Replace(sampleQuiz, "[x] Success.", "[ ] Success.", 1),
		"two correct options": strings.Replace(sampleQuiz, "[ ] Failure.", "[x] Failure.", 1),
		"missing why":         strings.Replace(sampleQuiz, "   Why: Zero is success.\n", "", 1),
		"two options only":    strings.Replace(strings.Replace(sampleQuiz, "   - [ ] Nothing printed.\n", "", 1), "   - [ ] Failure.\n", "", 1),
		"five options":        strings.Replace(sampleQuiz, "   - [ ] Failure.\n", "   - [ ] Failure.\n   - [ ] A.\n   - [ ] B.\n", 1),
		"duplicate option":    strings.Replace(sampleQuiz, "Nothing printed.", "Failure.", 1),
		"too few questions":   sampleQuiz[:strings.Index(sampleQuiz, "3. ")],
		"bad numbering":       strings.Replace(sampleQuiz, "2. Where", "3. Where", 1),
		"stray text":          sampleQuiz + "More text.\n",
		"unbalanced backtick": strings.Replace(sampleQuiz, "Success.\n   - [ ] Failure", "Suc`cess.\n   - [ ] Failure", 1),
	}
	for name, md := range cases {
		if _, err := ParseQuiz(md); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// Every shipped guide must carry a valid quiz; the failure names the file.
func TestShippedGuidesHaveQuizzes(t *testing.T) {
	files, err := fs.Glob(content.Files, "en/guides/*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no guides: %v", err)
	}
	for _, name := range files {
		raw, err := content.Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		g, err := ParseGuide(raw)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if len(g.Quiz) < MinQuizQuestions {
			t.Errorf("%s: no quiz", name)
		}
	}
}
