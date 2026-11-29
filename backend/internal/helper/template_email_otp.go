package helper

import (
	"fmt"
	"html/template"
)

const whatsAppGroupURL = "https://chat.whatsapp.com/LFW3nOq08WHLM21vIBKqIf"

// esc escapes user data placed in email HTML.
func esc(value string) string { return template.HTMLEscapeString(value) }

const detailCard = `<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="margin:16px 0;background:#f1f5fd;border:1px solid #dbe4f5;border-radius:12px;"><tr><td style="padding:16px 18px;font-size:15px;line-height:1.8;">%s</td></tr></table>`

func TemplateEmailOtp(name string, otp string) string {
	body := fmt.Sprintf(`<p>Halo %s,</p>
<p>Terima kasih telah mendaftar untuk menjadi bagian dari Telisik. Untuk melanjutkan proses pendaftaran, silakan gunakan kode One-Time Password (OTP) berikut:</p>
<div style="margin:20px 0;text-align:center;">
  <span style="display:inline-block;padding:14px 26px;font-size:36px;font-weight:800;letter-spacing:10px;color:#0b1f4d;background:#fff8e1;border:2px dashed #f5b301;border-radius:12px;">%s</span>
</div>
<p>Kode OTP ini hanya berlaku untuk satu kali penggunaan. Mohon tidak memberikan kode ini kepada siapa pun, termasuk yang mengaku dari tim Telisik.</p>
<p>Jika Anda tidak melakukan permintaan ini, abaikan email ini.</p>
<p style="margin-bottom:0;">Salam hangat,<br><b>Tim Telisik</b></p>`, esc(name), esc(otp))
	return EmailLayout(EmailContent{
		Preheader: "Kode verifikasi pendaftaran Telisik kamu: " + otp,
		Eyebrow:   "Verifikasi akun",
		Title:     "Kode verifikasi pendaftaran",
		BodyHTML:  template.HTML(body),
		Reason:    "Kamu menerima email ini karena ada permintaan pendaftaran akun Telisik dengan alamat ini.",
	})
}

func TemplateEmailRegisterGenerate(name string, email string, password string) string {
	body := fmt.Sprintf(`<p>Halo %s,</p>
<p>Selamat datang di Telisik! Kami dengan senang hati mengonfirmasi bahwa Anda telah menjadi bagian dari komunitas Telisik.</p>
<p>Untuk memulai, Anda dapat login menggunakan email dan password berikut:</p>
`+detailCard+`
<p><b>Catatan:</b> harap simpan informasi ini dengan baik dan rahasiakan. Segera ganti password setelah login pertama.</p>
<p>Silakan juga bergabung ke grup WhatsApp Telisik untuk info terbaru.</p>
<p style="margin-bottom:0;">Salam hangat,<br><b>Tim Telisik</b></p>`,
		esc(name), fmt.Sprintf("<b>Email:</b> %s<br><b>Password:</b> %s", esc(email), esc(password)))
	return EmailLayout(EmailContent{
		Preheader: "Akun Telisik kamu sudah siap dipakai.",
		Eyebrow:   "Akun baru",
		Title:     "Selamat datang di Telisik",
		BodyHTML:  template.HTML(body),
		CTALabel:  "Masuk Grup WhatsApp",
		CTAURL:    whatsAppGroupURL,
		Reason:    "Kamu menerima email ini karena admin Telisik membuatkan akun untuk alamat ini.",
	})
}

func TemplateProgramRegistrationSuccess(
	name string,
	email string,
	invoiceNumber string,
	programName string,
) string {
	body := fmt.Sprintf(`<p>Halo <b>%s</b>,</p>
<p>Terima kasih telah melakukan pendaftaran program di <b>Telisik</b>. Pendaftaran Anda telah kami terima dengan detail sebagai berikut:</p>
`+detailCard+`
<p>Mohon simpan nomor invoice tersebut sebagai bukti transaksi Anda. Informasi lanjutan terkait program akan kami sampaikan melalui email dan grup WhatsApp resmi Telisik.</p>
<p style="margin-bottom:0;">Salam hangat,<br><b>Tim Telisik</b></p>`,
		esc(name), fmt.Sprintf("<b>Nama Program</b>: %s<br><b>Email</b>: %s<br><b>Nomor Invoice</b>: %s", esc(programName), esc(email), esc(invoiceNumber)))
	return EmailLayout(EmailContent{
		Preheader: "Pendaftaran " + programName + " berhasil.",
		Eyebrow:   "Pendaftaran program",
		Title:     "Pendaftaran berhasil",
		BodyHTML:  template.HTML(body),
		CTALabel:  "Masuk Grup WhatsApp",
		CTAURL:    whatsAppGroupURL,
		Reason:    "Kamu menerima email ini karena mendaftar program di Telisik.",
	})
}
