package helper

import (
	"bytes"
	"html/template"
	"strings"
)

// WeeklyReportTryout is one TO line in the weekly progress email.
type WeeklyReportTryout struct {
	Title        string
	Completed    bool
	Total        int
	Trend        string // "naik 12", "turun 5", "sama", ""
	Rank         int
	Participants int
	TWK, TIU     int
	TKP          int
	PassedAll    bool
}

type WeeklyReportItem struct {
	When  string
	Title string
}

type WeeklyReportData struct {
	Name         string
	ProgramName  string
	PackageName  string
	Tryouts      []WeeklyReportTryout
	Weakest      string
	Upcoming     []WeeklyReportItem
	Note         string
	DashboardURL string
	NothingYet   bool
}

// weeklyReportBody is the inside of the email; EmailLayout adds the shared
// TELISIK header and footer.
var weeklyReportTemplate = template.Must(template.New("weekly").Parse(`<p style="margin-top:0;">Halo {{.Name}},</p>
{{if .NothingYet}}
  <p>Minggu ini belum ada tryout yang kamu selesaikan. Yuk kerjakan TO berikutnya supaya progresmu terukur.</p>
{{else}}
  <p>Berikut ringkasan hasil tryout paket <b>{{.PackageName}}</b> kamu sejauh ini.</p>
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border-collapse:collapse;font-size:14px;border:1px solid #e2e8f0;border-radius:10px;">
    <tr style="background:#f1f5fd;text-align:left;color:#0b1f4d;">
      <th style="padding:10px 8px;">TO</th><th style="padding:10px 8px;">TWK</th><th style="padding:10px 8px;">TIU</th>
      <th style="padding:10px 8px;">TKP</th><th style="padding:10px 8px;">Total</th><th style="padding:10px 8px;">Peringkat</th>
    </tr>
    {{range .Tryouts}}
    <tr style="border-top:1px solid #e2e8f0;">
      <td style="padding:10px 8px;">{{.Title}}</td>
      {{if .Completed}}
        <td style="padding:10px 8px;">{{.TWK}}</td><td style="padding:10px 8px;">{{.TIU}}</td><td style="padding:10px 8px;">{{.TKP}}</td>
        <td style="padding:10px 8px;"><b>{{.Total}}</b>{{if .Trend}}<br><span style="font-size:12px;color:#64748b;">{{.Trend}}</span>{{end}}</td>
        <td style="padding:10px 8px;">{{.Rank}} / {{.Participants}}</td>
      {{else}}
        <td style="padding:10px 8px;color:#94a3b8;" colspan="5">belum dikerjakan</td>
      {{end}}
    </tr>
    {{end}}
  </table>
  {{if .Weakest}}<p style="margin-top:16px;">Subtes terlemahmu saat ini: <b>{{.Weakest}}</b>. Fokuskan latihan minggu depan di sini.</p>{{end}}
{{end}}
{{if .Upcoming}}
  <p style="margin:18px 0 6px;"><b>Jadwal 7 hari ke depan</b></p>
  <ul style="margin:0;padding-left:18px;">{{range .Upcoming}}<li>{{.When}} — {{.Title}}</li>{{end}}</ul>
{{end}}
{{if .Note}}<div style="margin-top:18px;padding:14px 16px;background:#fff8e1;border:1px solid #fde68a;border-radius:10px;"><b>Informasi terbaru</b><br>{{.Note}}</div>{{end}}`))

// TemplateWeeklyReport renders the weekly progress email; values are escaped.
func TemplateWeeklyReport(data WeeklyReportData) (string, error) {
	var buffer bytes.Buffer
	if err := weeklyReportTemplate.Execute(&buffer, data); err != nil {
		return "", err
	}
	site := ""
	if data.DashboardURL != "" {
		site = strings.TrimSuffix(data.DashboardURL, "/tryout")
	}
	return EmailLayout(EmailContent{
		Preheader: "Ringkasan skor dan peringkat tryout kamu minggu ini.",
		Eyebrow:   "Laporan progres mingguan",
		Title:     data.ProgramName,
		BodyHTML:  template.HTML(buffer.String()),
		CTALabel:  "Buka TELISIK",
		CTAURL:    data.DashboardURL,
		SiteURL:   site,
		Reason:    "Kamu menerima email ini karena paketmu termasuk laporan progres mingguan.",
	}), nil
}
