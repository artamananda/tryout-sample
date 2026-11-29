package service

import (
	"strings"
	"testing"

	"github.com/artamananda/tryout-sample/internal/entity"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestHTMLToText(t *testing.T) {
	text := htmlToText(`<p>Halo <b>{nama}</b>,</p><p>TO 2 dibuka &amp; siap!<br>Semangat</p><ul><li>Satu</li><li>Dua</li></ul>`)
	assert.Equal(t, "Halo {nama},\nTO 2 dibuka & siap!\nSemangat\nSatu\nDua", text)
}

func TestValidateBlast(t *testing.T) {
	service := &NotificationService{}
	valid := model.BlastRequest{Title: "TO 2 dibuka", Message: "<p>Ayo kerjakan</p>", Channels: []string{"email", "web", "web"}, Audience: "all"}
	assert.NoError(t, service.validateBlast(&valid))
	assert.Equal(t, []string{"web", "email"}, valid.Channels, "channels are deduplicated in a fixed order")

	cases := map[string]model.BlastRequest{
		"no title":         {Message: "x", Channels: []string{"web"}, Audience: "all"},
		"empty message":    {Title: "x", Message: "<p> </p>", Channels: []string{"web"}, Audience: "all"},
		"no channel":       {Title: "x", Message: "x", Audience: "all"},
		"unknown channel":  {Title: "x", Message: "x", Channels: []string{"sms"}, Audience: "all"},
		"program missing":  {Title: "x", Message: "x", Channels: []string{"web"}, Audience: "program"},
		"bad audience":     {Title: "x", Message: "x", Channels: []string{"web"}, Audience: "everyone"},
		"javascript link":  {Title: "x", Message: "x", Channels: []string{"web"}, Audience: "all", LinkURL: "javascript:alert(1)"},
		"long button text": {Title: "x", Message: "x", Channels: []string{"web"}, Audience: "all", LinkLabel: strings.Repeat("a", 61)},
	}
	for name, request := range cases {
		request := request
		assert.Error(t, service.validateBlast(&request), name)
	}

	link := model.BlastRequest{Title: "x", Message: "x", Channels: []string{"web"}, Audience: "all", LinkURL: "/paket"}
	assert.NoError(t, service.validateBlast(&link), "web-app paths are allowed")
}

func TestBlastEmail(t *testing.T) {
	service := &NotificationService{WebURL: "https://telisik.id/"}
	blast := entity.Blast{Title: "Halo {nama}", Message: "<p>Halo {nama}, TO 2 sudah dibuka.</p>", EmailSubject: "Info untuk {nama}", LinkURL: "/tryout"}
	subject, body := service.blastEmail(blast, "Ani <script>")
	assert.Equal(t, "Info untuk Ani <script>", subject, "subjects are plain text")
	assert.Contains(t, body, "Halo Ani &lt;script&gt;, TO 2 sudah dibuka.", "names are escaped inside the HTML")
	assert.NotContains(t, body, "<script>")
	assert.Contains(t, body, `href="https://telisik.id/tryout"`, "web-app paths become full links")
	assert.Contains(t, body, "Buka TELISIK", "a link without a label gets a default button")
	assert.Contains(t, body, "TERAS BELAJAR ASIK", "the shared header is used")
}

func TestCanEmail(t *testing.T) {
	assert.True(t, canEmail("ani@example.com"))
	assert.False(t, canEmail("duplikat-dee1cd1e@telisik.invalid"))
	assert.False(t, canEmail(""))
}
