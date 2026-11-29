package jobs

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCleanGeneratedQuestion(t *testing.T) {
	good := GeneratedQuestion{Text: "Ibu kota?", Options: []string{"A. Jakarta", "B. Bandung", "C. Medan", "D. Surabaya", "E. Makassar"}, CorrectAnswer: "A"}
	cleaned, ok := cleanGeneratedQuestion(good)
	assert.True(t, ok)
	assert.Equal(t, []string{"Jakarta", "Bandung", "Medan", "Surabaya", "Makassar"}, cleaned.Options)
	assert.Equal(t, "Jakarta", cleaned.CorrectAnswer, "letter key becomes the option text")

	duplicate := good
	duplicate.Options = []string{"A. Jakarta", "B. Bandung", "C. jakarta", "D. Surabaya", "E. Makassar"}
	_, ok = cleanGeneratedQuestion(duplicate)
	assert.False(t, ok, "repeated choice is rejected")

	tooMany := good
	tooMany.Options = append(append([]string{}, good.Options...), "F. Bogor")
	_, ok = cleanGeneratedQuestion(tooMany)
	assert.False(t, ok, "more than five choices is rejected")

	badKey := good
	badKey.CorrectAnswer = "Palembang"
	_, ok = cleanGeneratedQuestion(badKey)
	assert.False(t, ok, "key must be one of the choices")
}
