package jobs

import (
	"log"
	"regexp"
	"strings"
)

var optionLabelPrefix = regexp.MustCompile(`^\s*[A-Ea-e][\.\)]\s*`)

// cleanGeneratedQuestion keeps a generated question only when it can be shown
// and scored safely: exactly five different choices and a key that points at
// one of them. Models sometimes repeat a choice (the tryout page then marked
// two answers at once) or return more than five.
func cleanGeneratedQuestion(question GeneratedQuestion) (GeneratedQuestion, bool) {
	if strings.TrimSpace(question.Text) == "" || len(question.Options) != 5 {
		return question, false
	}
	seen := map[string]bool{}
	options := make([]string, 0, len(question.Options))
	for _, option := range question.Options {
		text := strings.TrimSpace(optionLabelPrefix.ReplaceAllString(option, ""))
		key := strings.ToLower(text)
		if text == "" || seen[key] {
			return question, false
		}
		seen[key] = true
		options = append(options, text)
	}

	answer := strings.TrimSpace(optionLabelPrefix.ReplaceAllString(question.CorrectAnswer, ""))
	if len(answer) == 1 {
		index := int(strings.ToUpper(answer)[0] - 'A')
		if index < 0 || index >= len(options) {
			return question, false
		}
		answer = options[index]
	} else if !seen[strings.ToLower(answer)] {
		return question, false
	}

	question.Options = options
	question.CorrectAnswer = answer
	return question, true
}

// cleanGeneratedQuestions drops the questions cleanGeneratedQuestion rejects.
func cleanGeneratedQuestions(questions []GeneratedQuestion) []GeneratedQuestion {
	kept := make([]GeneratedQuestion, 0, len(questions))
	for _, question := range questions {
		if cleaned, ok := cleanGeneratedQuestion(question); ok {
			kept = append(kept, cleaned)
		} else {
			log.Printf("[QuestionGenerator] skipped a question with invalid choices: %.80q", question.Text)
		}
	}
	return kept
}
