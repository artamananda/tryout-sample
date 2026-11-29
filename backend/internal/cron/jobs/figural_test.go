package jobs

import (
	"encoding/base64"
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFiguralQuestions(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 60; i++ {
		kind := FiguralKinds[i%len(FiguralKinds)]
		q := NewFiguralQuestion(rng, kind)
		assert.Len(t, q.Options, 5)
		assert.Contains(t, q.Options, q.CorrectAnswer)
		_, ok := cleanGeneratedQuestion(q.GeneratedQuestion)
		assert.True(t, ok, "figural question passes the same checks as AI questions")
		assert.True(t, strings.HasPrefix(q.ImageURL, "data:image/svg+xml;base64,"))
		svg, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(q.ImageURL, "data:image/svg+xml;base64,"))
		assert.NoError(t, err)
		assert.Contains(t, string(svg), ">E</text>", "answers A-E are drawn")
		assert.Contains(t, q.Explanation, q.CorrectAnswer, "explanation names the right picture")
	}
}

func TestFiguralAnswersAreDistinct(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 200; i++ {
		base := randomFigure(rng)
		seen := map[string]bool{}
		for _, tr := range transforms {
			seen[base.apply(tr).key()] = true
		}
		assert.Len(t, seen, 8, "every symmetry of a figure looks different")
	}
}

func TestSeriesAnswerIsNotAShownFrame(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	for i := 0; i < 50; i++ {
		base := randomFigure(rng)
		frames := []figure{base, base.apply(transforms[1]), base.apply(transforms[2])}
		next := base.apply(transforms[3])
		for _, f := range frames {
			assert.NotEqual(t, f.key(), next.key())
		}
	}
}

func TestRotationIsCorrect(t *testing.T) {
	// A single cell at the top-left goes to the top-right after 90° clockwise.
	f := figure{cells: []cell{{0, 0}}, marker: cell{0, 0}}
	assert.Equal(t, cell{3, 0}, f.apply(transforms[1]).cells[0])
	assert.Equal(t, cell{3, 3}, f.apply(transforms[2]).cells[0])
	assert.Equal(t, cell{0, 3}, f.apply(transforms[3]).cells[0])
	assert.Equal(t, cell{3, 0}, f.apply(transforms[4]).cells[0], "vertical mirror flips left/right")
}
