package jobs

import (
	"encoding/base64"
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

// Figural TIU questions (rotation, reflection, picture series) are drawn in
// code instead of by the language model: the model cannot draw, and a drawn
// shape whose transformation is computed is right by construction.
//
// A figure is a set of cells on a small grid plus one marked cell, chosen so
// that all eight rotations/reflections look different.

const figGrid = 4

type cell struct{ x, y int }

type figure struct {
	cells  []cell
	marker cell
}

type transform struct {
	name  string
	apply func(c cell) cell
}

// The eight symmetries of the square grid.
var transforms = []transform{
	{"identitas", func(c cell) cell { return c }},
	{"rotasi 90° searah jarum jam", func(c cell) cell { return cell{figGrid - 1 - c.y, c.x} }},
	{"rotasi 180°", func(c cell) cell { return cell{figGrid - 1 - c.x, figGrid - 1 - c.y} }},
	{"rotasi 90° berlawanan arah jarum jam", func(c cell) cell { return cell{c.y, figGrid - 1 - c.x} }},
	{"pencerminan terhadap garis tegak", func(c cell) cell { return cell{figGrid - 1 - c.x, c.y} }},
	{"pencerminan terhadap garis mendatar", func(c cell) cell { return cell{c.x, figGrid - 1 - c.y} }},
	{"pencerminan terhadap diagonal", func(c cell) cell { return cell{c.y, c.x} }},
	{"pencerminan terhadap diagonal lain", func(c cell) cell { return cell{figGrid - 1 - c.y, figGrid - 1 - c.x} }},
}

func (f figure) apply(t transform) figure {
	out := figure{marker: t.apply(f.marker)}
	for _, c := range f.cells {
		out.cells = append(out.cells, t.apply(c))
	}
	return out
}

// key identifies how a figure looks, so different-looking figures differ.
func (f figure) key() string {
	parts := make([]string, 0, len(f.cells))
	for _, c := range f.cells {
		parts = append(parts, fmt.Sprintf("%d,%d", c.x, c.y))
	}
	sort.Strings(parts)
	return strings.Join(parts, ";") + fmt.Sprintf("|%d,%d", f.marker.x, f.marker.y)
}

// randomFigure grows a connected shape of 5-6 cells and marks one cell; it
// retries until every symmetry of it looks different.
func randomFigure(rng *rand.Rand) figure {
	for {
		size := 5 + rng.Intn(2)
		taken := map[cell]bool{{rng.Intn(figGrid), rng.Intn(figGrid)}: true}
		for len(taken) < size {
			var frontier []cell
			for c := range taken {
				for _, d := range []cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					n := cell{c.x + d.x, c.y + d.y}
					if n.x >= 0 && n.y >= 0 && n.x < figGrid && n.y < figGrid && !taken[n] {
						frontier = append(frontier, n)
					}
				}
			}
			sort.Slice(frontier, func(i, j int) bool {
				return frontier[i].y*figGrid+frontier[i].x < frontier[j].y*figGrid+frontier[j].x
			})
			taken[frontier[rng.Intn(len(frontier))]] = true
		}
		f := figure{}
		for c := range taken {
			f.cells = append(f.cells, c)
		}
		sort.Slice(f.cells, func(i, j int) bool { return f.cells[i].y*figGrid+f.cells[i].x < f.cells[j].y*figGrid+f.cells[j].x })
		f.marker = f.cells[rng.Intn(len(f.cells))]

		seen := map[string]bool{}
		for _, t := range transforms {
			seen[f.apply(t).key()] = true
		}
		if len(seen) == len(transforms) {
			return f
		}
	}
}

const (
	figCell  = 16
	figBox   = figGrid*figCell + 16
	figGap   = 18
	figLabel = 22
)

// drawFigure renders one figure in a framed box at (x, y).
func drawFigure(b *strings.Builder, f figure, x, y int, caption string) {
	fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="%d" rx="8" fill="#fff" stroke="#cbd5e1"/>`, x, y, figBox, figBox)
	ox, oy := x+8, y+8
	for _, c := range f.cells {
		fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="%d" fill="#1e3a8a" stroke="#fff" stroke-width="1.5"/>`,
			ox+c.x*figCell, oy+c.y*figCell, figCell, figCell)
	}
	fmt.Fprintf(b, `<circle cx="%d" cy="%d" r="4" fill="#f5b301"/>`, ox+f.marker.x*figCell+figCell/2, oy+f.marker.y*figCell+figCell/2)
	if caption != "" {
		fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" font-family="Arial, sans-serif" font-size="14" font-weight="700" fill="#0f172a">%s</text>`,
			x+figBox/2, y+figBox+16, caption)
	}
}

func drawQuestionMark(b *strings.Builder, x, y int) {
	fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="%d" rx="8" fill="#f8fafc" stroke="#cbd5e1" stroke-dasharray="5 4"/>`, x, y, figBox, figBox)
	fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" font-family="Arial, sans-serif" font-size="32" font-weight="700" fill="#94a3b8">?</text>`, x+figBox/2, y+figBox/2+11)
}

// figuralSVG draws the question row (prompt figures) above the answer row A-E.
func figuralSVG(prompt []figure, withQuestionMark bool, answers []figure) string {
	promptCount := len(prompt)
	if withQuestionMark {
		promptCount++
	}
	cols := len(answers)
	if promptCount > cols {
		cols = promptCount
	}
	width := cols*(figBox+figGap) - figGap + 20
	height := 2*(figBox+figLabel) + 46
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d">`, width, height, width, height)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#ffffff"/>`, width, height)

	rowWidth := promptCount*(figBox+figGap) - figGap
	x := (width - rowWidth) / 2
	for _, f := range prompt {
		drawFigure(&b, f, x, 10, "")
		x += figBox + figGap
	}
	if withQuestionMark {
		drawQuestionMark(&b, x, 10)
	}

	y := 10 + figBox + figLabel + 14
	fmt.Fprintf(&b, `<line x1="10" y1="%d" x2="%d" y2="%d" stroke="#e2e8f0"/>`, y-8, width-10, y-8)
	rowWidth = len(answers)*(figBox+figGap) - figGap
	x = (width - rowWidth) / 2
	for i, f := range answers {
		drawFigure(&b, f, x, y, string(rune('A'+i)))
		x += figBox + figGap
	}
	b.WriteString(`</svg>`)
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(b.String()))
}

// FiguralQuestion is a ready-to-save TIU picture question.
type FiguralQuestion struct {
	GeneratedQuestion
	ImageURL string
	Topic    string
}

// answerSet puts the correct figure among four distinct wrong ones and returns
// the figures in A-E order with the letter of the correct one.
func answerSet(rng *rand.Rand, correct figure, wrong []figure) ([]figure, int) {
	answers := append([]figure{correct}, wrong[:4]...)
	order := rng.Perm(len(answers))
	shuffled := make([]figure, len(answers))
	correctIndex := 0
	for to, from := range order {
		shuffled[to] = answers[from]
		if from == 0 {
			correctIndex = to
		}
	}
	return shuffled, correctIndex
}

// distinctOthers returns the base figure under every transform except skip,
// in random order.
func distinctOthers(rng *rand.Rand, base figure, skip ...int) []figure {
	skipped := map[int]bool{}
	for _, s := range skip {
		skipped[s] = true
	}
	var out []figure
	for i, t := range transforms {
		if !skipped[i] {
			out = append(out, base.apply(t))
		}
	}
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func figuralChoices() []string {
	return []string{"Gambar A", "Gambar B", "Gambar C", "Gambar D", "Gambar E"}
}

// NewFiguralQuestion builds one figural question: kind is "rotasi",
// "refleksi" or "deret".
func NewFiguralQuestion(rng *rand.Rand, kind string) FiguralQuestion {
	base := randomFigure(rng)
	var (
		prompt  []figure
		mark    bool
		answers []figure
		correct int
		text    string
		explain string
		topic   string
	)
	switch kind {
	case "refleksi":
		t := 4 + rng.Intn(2) // vertical or horizontal mirror line
		prompt = []figure{base}
		answers, correct = answerSet(rng, base.apply(transforms[t]), distinctOthers(rng, base, 0, t))
		line := "tegak (vertikal) di sebelah kanan gambar"
		if t == 5 {
			line = "mendatar (horizontal) di bawah gambar"
		}
		text = fmt.Sprintf("<p>Perhatikan gambar pada baris atas. Jika gambar tersebut dicerminkan terhadap garis %s, gambar manakah pada baris bawah yang merupakan hasil pencerminannya?</p>", line)
		explain = fmt.Sprintf("Pencerminan terhadap garis %s membalik posisi setiap kotak dan titik kuning terhadap garis itu, tanpa memutar gambar. Hanya Gambar %c yang sesuai; pilihan lain adalah hasil rotasi atau pencerminan terhadap garis yang berbeda.", strings.Split(line, " (")[0], 'A'+correct)
		topic = "Figural: Pencerminan Gambar"
	case "deret":
		step := []int{1, 3}[rng.Intn(2)] // turn 90° clockwise or counter-clockwise each step
		// Three frames and a gap: the answer (a 270° turn) is never one of
		// the frames already shown, unlike a fifth frame after four 90° turns.
		frames := []figure{base}
		for i := 0; i < 2; i++ {
			frames = append(frames, frames[len(frames)-1].apply(transforms[step]))
		}
		next := frames[2].apply(transforms[step])
		prompt, mark = frames, true
		var wrong []figure
		for _, f := range distinctOthers(rng, base) {
			if f.key() != next.key() {
				wrong = append(wrong, f)
			}
		}
		answers, correct = answerSet(rng, next, wrong)
		direction := "searah jarum jam"
		if step == 3 {
			direction = "berlawanan arah jarum jam"
		}
		text = "<p>Perhatikan deret gambar pada baris atas. Gambar manakah pada baris bawah yang paling tepat untuk menggantikan tanda tanya (?)?</p>"
		explain = fmt.Sprintf("Setiap langkah, gambar diputar 90° %s (perhatikan posisi titik kuning). Gambar berikutnya adalah hasil putaran 90° %s dari gambar ketiga, yaitu Gambar %c.", direction, direction, 'A'+correct)
		topic = "Figural: Deret Gambar"
	default: // rotasi
		t := 1 + rng.Intn(3)
		prompt = []figure{base}
		answers, correct = answerSet(rng, base.apply(transforms[t]), distinctOthers(rng, base, 0, t))
		text = fmt.Sprintf("<p>Perhatikan gambar pada baris atas. Jika gambar tersebut diputar %s, gambar manakah pada baris bawah yang merupakan hasil putarannya?</p>", strings.TrimPrefix(transforms[t].name, "rotasi "))
		explain = fmt.Sprintf("Rotasi %s memindahkan setiap kotak dan titik kuning mengikuti putaran tanpa membalik gambar. Gambar %c adalah hasil putaran yang tepat; pilihan lain adalah putaran dengan sudut lain atau hasil pencerminan (gambar terbalik).", strings.TrimPrefix(transforms[t].name, "rotasi "), 'A'+correct)
		topic = "Figural: Rotasi Gambar"
	}

	choices := figuralChoices()
	return FiguralQuestion{
		GeneratedQuestion: GeneratedQuestion{
			Text:          text,
			Options:       choices,
			CorrectAnswer: choices[correct],
			Explanation:   explain,
		},
		ImageURL: figuralSVG(prompt, mark, answers),
		Topic:    topic,
	}
}

// FiguralKinds are the figural question kinds, used in rotation.
var FiguralKinds = []string{"rotasi", "refleksi", "deret"}
