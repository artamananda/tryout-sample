package helper

import (
	"bytes"
	"html/template"
	"strings"
)

// EmailContent is the inside of a TELISIK email; EmailLayout adds the header
// and footer every email shares.
type EmailContent struct {
	// Preheader is the grey preview line mail apps show after the subject.
	Preheader string
	// Eyebrow is the small line above the title, e.g. "Laporan mingguan".
	Eyebrow string
	Title   string
	// BodyHTML is trusted HTML (written by the system or an admin).
	BodyHTML template.HTML
	CTALabel string
	CTAURL   string
	// SiteURL links the wordmark and footer; empty hides those links.
	SiteURL string
	// Reason tells the reader why they got the email.
	Reason string
}

const supportWhatsApp = "https://wa.me/6283193592551"

// Tables and inline styles: mail apps (Gmail, Outlook) ignore <style> blocks
// and flexbox, so this is what renders the same everywhere.
var emailLayoutTemplate = template.Must(template.New("layout").Parse(`<!doctype html>
<html lang="id"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{{.Title}}</title></head>
<body style="margin:0;padding:0;background:#eef2f8;font-family:Arial,Helvetica,sans-serif;color:#0f172a;">
<div style="display:none;max-height:0;overflow:hidden;opacity:0;">{{.Preheader}}</div>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#eef2f8;">
<tr><td align="center" style="padding:24px 12px;">
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:600px;">
    <tr><td style="background:#0b1f4d;border-radius:16px 16px 0 0;padding:22px 28px;">
      <table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr>
        <td style="font-size:24px;font-weight:800;letter-spacing:1px;color:#f5b301;">
          {{if .SiteURL}}<a href="{{.SiteURL}}" style="color:#f5b301;text-decoration:none;">TELISIK</a>{{else}}TELISIK{{end}}
          <div style="font-size:11px;font-weight:700;letter-spacing:2px;color:#cbd5e1;margin-top:2px;">TERAS BELAJAR ASIK</div>
        </td>
        {{if .Eyebrow}}<td align="right" style="font-size:12px;color:#cbd5e1;">{{.Eyebrow}}</td>{{end}}
      </tr></table>
    </td></tr>
    <tr><td style="height:4px;background:#f5b301;line-height:4px;font-size:0;">&nbsp;</td></tr>
    <tr><td style="background:#ffffff;padding:28px;border-radius:0 0 16px 16px;">
      {{if .Title}}<h1 style="margin:0 0 16px;font-size:22px;line-height:1.3;color:#0b1f4d;">{{.Title}}</h1>{{end}}
      <div style="font-size:15px;line-height:1.7;color:#1f2937;">{{.BodyHTML}}</div>
      {{if and .CTALabel .CTAURL}}
      <table role="presentation" cellpadding="0" cellspacing="0" style="margin-top:24px;"><tr>
        <td style="background:#2563eb;border-radius:10px;">
          <a href="{{.CTAURL}}" style="display:inline-block;padding:12px 22px;font-size:15px;font-weight:700;color:#ffffff;text-decoration:none;">{{.CTALabel}}</a>
        </td>
      </tr></table>
      {{end}}
    </td></tr>
    <tr><td style="padding:20px 12px;text-align:center;font-size:12px;line-height:1.6;color:#64748b;">
      {{if .Reason}}<div>{{.Reason}}</div>{{end}}
      <div style="margin-top:6px;">
        Butuh bantuan? <a href="` + supportWhatsApp + `" style="color:#2563eb;text-decoration:none;">Hubungi kami di WhatsApp</a>
        {{if .SiteURL}} · <a href="{{.SiteURL}}" style="color:#2563eb;text-decoration:none;">Buka TELISIK</a>{{end}}
      </div>
      <div style="margin-top:6px;color:#94a3b8;">© TELISIK · Teras Belajar Asik. Email ini dikirim otomatis, mohon tidak membalas.</div>
    </td></tr>
  </table>
</td></tr>
</table>
</body></html>`))

// EmailLayout renders content inside the shared TELISIK header and footer.
func EmailLayout(content EmailContent) string {
	var buf bytes.Buffer
	if err := emailLayoutTemplate.Execute(&buf, content); err != nil {
		// The template is fixed and the data has no failing fields.
		return string(content.BodyHTML)
	}
	return buf.String()
}

// PlainTextToHTML turns typed text into paragraphs with line breaks, escaping
// any HTML in it.
func PlainTextToHTML(text string) template.HTML {
	var b strings.Builder
	for _, paragraph := range strings.Split(strings.TrimSpace(text), "\n\n") {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		escaped := template.HTMLEscapeString(paragraph)
		b.WriteString(`<p style="margin:0 0 12px;">` + strings.ReplaceAll(escaped, "\n", "<br>") + `</p>`)
	}
	return template.HTML(b.String())
}
