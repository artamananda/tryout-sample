package service

import (
	"context"
	"errors"
	"fmt"
	"html"
	"html/template"
	"log"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/artamananda/tryout-sample/internal/entity"
	"github.com/artamananda/tryout-sample/internal/exception"
	"github.com/artamananda/tryout-sample/internal/helper"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

// NotificationService keeps the web notifications (bell menu) and sends
// blasts: one admin message to many participants by web and/or email.
type NotificationService struct {
	DB       *gorm.DB
	SendMail func(to string, subject string, html string) error
	WebURL   string
	Now      func() time.Time
	// emailPause spaces out blast emails so the SMTP server is not flooded.
	EmailPause time.Duration
}

func (service *NotificationService) now() time.Time {
	if service.Now != nil {
		return service.Now()
	}
	return time.Now()
}

// Notify adds one notification for a user. Failures are logged, never
// returned: a notification must not break the action that caused it.
func (service *NotificationService) Notify(ctx context.Context, userID uuid.UUID, title string, body string, link string, category string) {
	if service == nil || service.DB == nil {
		return
	}
	notification := entity.Notification{UserID: userID, Title: truncateRunes(title, 150), Body: body, LinkURL: link, Category: category, CreatedAt: service.now()}
	if err := service.DB.WithContext(ctx).Create(&notification).Error; err != nil {
		log.Printf("notify %s: %v", userID, err)
	}
}

func (service *NotificationService) List(ctx context.Context, userID string, page int, limit int) (model.NotificationListResponse, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	response := model.NotificationListResponse{Page: page, Limit: limit, Items: []entity.Notification{}}
	db := service.DB.WithContext(ctx).Model(&entity.Notification{}).Where("user_id = ?", userID)
	if err := db.Count(&response.Total).Error; err != nil {
		return response, err
	}
	if err := service.DB.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").
		Limit(limit).Offset((page - 1) * limit).Find(&response.Items).Error; err != nil {
		return response, err
	}
	unread, err := service.UnreadCount(ctx, userID)
	response.Unread = unread
	return response, err
}

func (service *NotificationService) UnreadCount(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := service.DB.WithContext(ctx).Model(&entity.Notification{}).Where("user_id = ? AND read_at IS NULL", userID).Count(&count).Error
	return count, err
}

// MarkRead marks one of the user's own notifications as read.
func (service *NotificationService) MarkRead(ctx context.Context, userID string, notificationID string) error {
	if _, err := uuid.Parse(notificationID); err != nil {
		return exception.NotFoundError{Message: "notifikasi tidak ditemukan"}
	}
	result := service.DB.WithContext(ctx).Model(&entity.Notification{}).
		Where("notification_id = ? AND user_id = ?", notificationID, userID).
		Update("read_at", gorm.Expr("COALESCE(read_at, ?)", service.now()))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return exception.NotFoundError{Message: "notifikasi tidak ditemukan"}
	}
	return nil
}

func (service *NotificationService) MarkAllRead(ctx context.Context, userID string) error {
	return service.DB.WithContext(ctx).Model(&entity.Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).Update("read_at", service.now()).Error
}

// ---------------------------------------------------------------- blasts

type blastRecipient struct {
	UserID uuid.UUID
	Name   string
	Email  string
}

// canEmail filters out addresses that cannot receive mail, such as the
// duplikat-...@telisik.invalid markers left on merged accounts.
func canEmail(address string) bool {
	address = strings.TrimSpace(address)
	return strings.Contains(address, "@") && !strings.HasSuffix(strings.ToLower(address), ".invalid")
}

func (service *NotificationService) validateBlast(request *model.BlastRequest) error {
	request.Title = strings.TrimSpace(request.Title)
	request.LinkURL = strings.TrimSpace(request.LinkURL)
	request.LinkLabel = strings.TrimSpace(request.LinkLabel)
	request.EmailSubject = strings.TrimSpace(request.EmailSubject)
	if request.Title == "" || len([]rune(request.Title)) > 150 {
		return exception.BadRequestError{Message: "judul wajib diisi, maksimal 150 karakter"}
	}
	if strings.TrimSpace(htmlToText(request.Message)) == "" {
		return exception.BadRequestError{Message: "isi pesan wajib diisi"}
	}
	if len([]rune(request.EmailSubject)) > 150 {
		return exception.BadRequestError{Message: "subject email maksimal 150 karakter"}
	}
	if len([]rune(request.LinkLabel)) > 60 {
		return exception.BadRequestError{Message: "teks tombol maksimal 60 karakter"}
	}
	if request.LinkURL != "" && !strings.HasPrefix(request.LinkURL, "/") {
		parsed, err := url.Parse(request.LinkURL)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			return exception.BadRequestError{Message: "link harus halaman web TELISIK (diawali /) atau alamat http(s)"}
		}
	}
	channels := map[string]bool{}
	for _, channel := range request.Channels {
		if channel != entity.BlastChannelWeb && channel != entity.BlastChannelEmail {
			return exception.BadRequestError{Message: "saluran blast hanya web atau email"}
		}
		channels[channel] = true
	}
	if len(channels) == 0 {
		return exception.BadRequestError{Message: "pilih minimal satu saluran: web atau email"}
	}
	request.Channels = request.Channels[:0]
	for _, channel := range []string{entity.BlastChannelWeb, entity.BlastChannelEmail} {
		if channels[channel] {
			request.Channels = append(request.Channels, channel)
		}
	}
	switch request.Audience {
	case "all":
		request.ProgramID, request.PackageCodes = "", nil
	case "program":
		if _, err := uuid.Parse(request.ProgramID); err != nil {
			return exception.BadRequestError{Message: "pilih program tujuan"}
		}
	default:
		return exception.BadRequestError{Message: "target penerima harus semua peserta atau satu program"}
	}
	return nil
}

func (service *NotificationService) recipients(ctx context.Context, request model.BlastRequest) ([]blastRecipient, error) {
	var rows []blastRecipient
	db := service.DB.WithContext(ctx)
	if request.Audience == "all" {
		err := db.Raw(`SELECT user_id, name, email FROM users WHERE role = 'user' ORDER BY created_at`).Scan(&rows).Error
		return rows, err
	}
	query := `SELECT DISTINCT u.user_id, u.name, u.email, u.created_at
		FROM transaction_programs tp
		JOIN users u ON u.user_id = tp.user_id
		LEFT JOIN packages p ON p.package_id = tp.package_id
		WHERE tp.program_id = ? AND tp.status = 'PAID'`
	args := []interface{}{request.ProgramID}
	if len(request.PackageCodes) > 0 {
		query += ` AND p.code IN ?`
		args = append(args, request.PackageCodes)
	}
	err := db.Raw(query+` ORDER BY u.created_at`, args...).Scan(&rows).Error
	return rows, err
}

// PreviewBlast counts who would receive the blast.
func (service *NotificationService) PreviewBlast(ctx context.Context, request model.BlastRequest) (model.BlastPreviewResponse, error) {
	if len(request.Channels) == 0 {
		request.Channels = []string{entity.BlastChannelWeb}
	}
	if strings.TrimSpace(request.Title) == "" {
		request.Title = "preview"
	}
	if strings.TrimSpace(request.Message) == "" {
		request.Message = "preview"
	}
	if err := service.validateBlast(&request); err != nil {
		return model.BlastPreviewResponse{}, err
	}
	rows, err := service.recipients(ctx, request)
	if err != nil {
		return model.BlastPreviewResponse{}, err
	}
	result := model.BlastPreviewResponse{Recipients: len(rows)}
	for _, row := range rows {
		if canEmail(row.Email) {
			result.EmailRecipients++
		}
	}
	return result, nil
}

// blastLink makes a web-app path absolute for emails.
func (service *NotificationService) blastLink(link string) string {
	if strings.HasPrefix(link, "/") && service.WebURL != "" {
		return strings.TrimRight(service.WebURL, "/") + link
	}
	return link
}

func personalise(text string, name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Peserta"
	}
	return strings.ReplaceAll(text, "{nama}", name)
}

// blastEmail renders one participant's email.
func (service *NotificationService) blastEmail(blast entity.Blast, name string) (string, string) {
	subject := blast.EmailSubject
	if subject == "" {
		subject = blast.Title
	}
	subject = strings.Join(strings.Fields(personalise(subject, name)), " ")
	body := personalise(blast.Message, template.HTMLEscapeString(name))
	label := blast.LinkLabel
	if label == "" && blast.LinkURL != "" {
		label = "Buka TELISIK"
	}
	return subject, helper.EmailLayout(helper.EmailContent{
		Preheader: truncateRunes(htmlToText(personalise(blast.Message, name)), 120),
		Eyebrow:   "Info TELISIK",
		Title:     personalise(blast.Title, name),
		BodyHTML:  template.HTML(body),
		CTALabel:  label,
		CTAURL:    service.blastLink(blast.LinkURL),
		SiteURL:   strings.TrimRight(service.WebURL, "/"),
		Reason:    "Kamu menerima email ini karena terdaftar sebagai peserta TELISIK.",
	})
}

func blastFromRequest(request model.BlastRequest) entity.Blast {
	blast := entity.Blast{
		Title:        request.Title,
		Message:      request.Message,
		LinkURL:      request.LinkURL,
		LinkLabel:    request.LinkLabel,
		EmailSubject: request.EmailSubject,
		Channels:     pq.StringArray(request.Channels),
		Audience:     request.Audience,
		PackageCodes: pq.StringArray(request.PackageCodes),
	}
	if blast.PackageCodes == nil {
		blast.PackageCodes = pq.StringArray{}
	}
	if id, err := uuid.Parse(request.ProgramID); err == nil {
		blast.ProgramID = &id
	}
	return blast
}

// PreviewEmail renders the blast email for a sample participant, for the CMS
// preview. Only the fields that shape the email are checked.
func (service *NotificationService) PreviewEmail(request model.BlastRequest) (string, string) {
	request.Title = strings.TrimSpace(request.Title)
	if request.Title == "" {
		request.Title = "Judul pesan"
	}
	if strings.TrimSpace(htmlToText(request.Message)) == "" {
		request.Message = "<p>Isi pesan akan tampil di sini.</p>"
	}
	return service.blastEmail(blastFromRequest(request), "Budi Santoso")
}

// SendTestEmail sends the blast email to the admin only, to check it.
func (service *NotificationService) SendTestEmail(ctx context.Context, request model.BlastRequest, adminID string) (string, error) {
	request.Channels = []string{entity.BlastChannelEmail}
	if request.Audience == "" {
		request.Audience = "all"
	}
	if err := service.validateBlast(&request); err != nil {
		return "", err
	}
	var admin entity.User
	if err := service.DB.WithContext(ctx).Where("user_id = ?", adminID).First(&admin).Error; err != nil {
		return "", exception.NotFoundError{Message: "akun admin tidak ditemukan"}
	}
	if !canEmail(admin.Email) {
		return "", exception.BadRequestError{Message: "akun admin tidak punya email yang valid"}
	}
	subject, body := service.blastEmail(blastFromRequest(request), admin.Name)
	if err := service.SendMail(admin.Email, "[TES] "+subject, body); err != nil {
		return "", fmt.Errorf("gagal mengirim email tes: %w", err)
	}
	return admin.Email, nil
}

// SendBlast stores the blast, adds the web notifications right away and sends
// the emails in the background (their progress is saved on the blast).
func (service *NotificationService) SendBlast(ctx context.Context, request model.BlastRequest, adminID string) (entity.Blast, error) {
	if err := service.validateBlast(&request); err != nil {
		return entity.Blast{}, err
	}
	rows, err := service.recipients(ctx, request)
	if err != nil {
		return entity.Blast{}, err
	}
	if len(rows) == 0 {
		return entity.Blast{}, exception.BadRequestError{Message: "tidak ada peserta yang cocok dengan target ini"}
	}

	blast := blastFromRequest(request)
	blast.Status = "SENDING"
	blast.Recipients = len(rows)
	blast.CreatedAt = service.now()
	if id, err := uuid.Parse(adminID); err == nil {
		blast.CreatedBy = &id
	}
	sendsEmail := false
	for _, channel := range blast.Channels {
		if channel == entity.BlastChannelEmail {
			sendsEmail = true
		}
	}

	err = service.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&blast).Error; err != nil {
			return err
		}
		for _, channel := range blast.Channels {
			if channel != entity.BlastChannelWeb {
				continue
			}
			body := truncateRunes(htmlToText(blast.Message), 500)
			notifications := make([]entity.Notification, 0, len(rows))
			for _, row := range rows {
				blastID := blast.BlastID
				notifications = append(notifications, entity.Notification{
					UserID:    row.UserID,
					Title:     personalise(blast.Title, row.Name),
					Body:      personalise(body, row.Name),
					LinkURL:   blast.LinkURL,
					Category:  entity.NotificationCategoryBlast,
					BlastID:   &blastID,
					CreatedAt: blast.CreatedAt,
				})
			}
			if err := tx.CreateInBatches(&notifications, 500).Error; err != nil {
				return err
			}
			blast.WebSent = len(notifications)
		}
		if !sendsEmail {
			finished := service.now()
			blast.Status, blast.FinishedAt = "SENT", &finished
		}
		return tx.Model(&entity.Blast{}).Where("blast_id = ?", blast.BlastID).
			Updates(map[string]interface{}{"web_sent": blast.WebSent, "status": blast.Status, "finished_at": blast.FinishedAt}).Error
	})
	if err != nil {
		return entity.Blast{}, err
	}

	if sendsEmail {
		go service.sendBlastEmails(blast, rows)
	}
	return blast, nil
}

func (service *NotificationService) sendBlastEmails(blast entity.Blast, rows []blastRecipient) {
	ctx := context.Background()
	sent, failed := 0, 0
	save := func(final bool) {
		changes := map[string]interface{}{"email_sent": sent, "email_failed": failed}
		if final {
			finished := service.now()
			status := "SENT"
			if sent == 0 && failed > 0 {
				status = "FAILED"
			}
			changes["status"], changes["finished_at"] = status, finished
		}
		if err := service.DB.WithContext(ctx).Model(&entity.Blast{}).Where("blast_id = ?", blast.BlastID).Updates(changes).Error; err != nil {
			log.Printf("blast %s: save progress: %v", blast.BlastID, err)
		}
	}
	seen := map[string]bool{}
	for i, row := range rows {
		address := strings.ToLower(strings.TrimSpace(row.Email))
		if !canEmail(address) || seen[address] {
			continue
		}
		seen[address] = true
		subject, body := service.blastEmail(blast, row.Name)
		if err := service.SendMail(row.Email, subject, body); err != nil {
			failed++
			log.Printf("blast %s: email %s: %v", blast.BlastID, row.UserID, err)
		} else {
			sent++
		}
		if (i+1)%20 == 0 {
			save(false)
		}
		if service.EmailPause > 0 {
			time.Sleep(service.EmailPause)
		}
	}
	save(true)
}

func (service *NotificationService) ListBlasts(ctx context.Context, limit int) ([]entity.Blast, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	blasts := []entity.Blast{}
	err := service.DB.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&blasts).Error
	return blasts, err
}

func (service *NotificationService) FindBlast(ctx context.Context, id string) (entity.Blast, error) {
	var blast entity.Blast
	if _, err := uuid.Parse(id); err != nil {
		return blast, exception.NotFoundError{Message: "blast tidak ditemukan"}
	}
	err := service.DB.WithContext(ctx).Where("blast_id = ?", id).First(&blast).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return blast, exception.NotFoundError{Message: "blast tidak ditemukan"}
	}
	return blast, err
}

// ---------------------------------------------------------------- text helpers

var (
	blockTags = regexp.MustCompile(`(?i)</(p|div|li|h[1-6])>|<br\s*/?>`)
	anyTag    = regexp.MustCompile(`<[^>]*>`)
	spaces    = regexp.MustCompile(`[ \t]+`)
	newlines  = regexp.MustCompile(`\n{3,}`)
)

// htmlToText turns editor HTML into readable plain text for web notifications.
func htmlToText(value string) string {
	text := blockTags.ReplaceAllString(value, "\n")
	text = anyTag.ReplaceAllString(text, "")
	text = html.UnescapeString(text)
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(spaces.ReplaceAllString(line, " "))
	}
	return strings.TrimSpace(newlines.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
}

func truncateRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return strings.TrimSpace(string(runes[:max-1])) + "…"
}
