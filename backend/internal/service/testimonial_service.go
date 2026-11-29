package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/artamananda/tryout-sample/internal/entity"
	"github.com/artamananda/tryout-sample/internal/exception"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/artamananda/tryout-sample/internal/repository"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TestimonialService manages the landing-page testimonials.
type TestimonialService struct {
	DB             *gorm.DB
	UserRepository *repository.UserRepository
	// Notifier tells participants about the review (optional).
	Notifier *NotificationService
}

// List returns testimonials in display order. Public callers get only the
// published ones and no account details beyond name, photo and badges.
func (service *TestimonialService) List(ctx context.Context, admin bool) ([]model.TestimonialResponse, error) {
	var testimonials []entity.Testimonial
	query := service.DB.WithContext(ctx).Order("sort_order ASC, created_at ASC")
	if !admin {
		query = query.Where("is_published = TRUE")
	}
	if err := query.Find(&testimonials).Error; err != nil {
		return nil, err
	}

	var userIDs []uuid.UUID
	for _, testimonial := range testimonials {
		if testimonial.UserID != nil {
			userIDs = append(userIDs, *testimonial.UserID)
		}
	}
	users := map[uuid.UUID]entity.User{}
	packages := map[uuid.UUID]model.PackageBadge{}
	if len(userIDs) > 0 {
		found, err := service.UserRepository.FindByIDs(ctx, userIDs)
		if err != nil {
			return nil, err
		}
		for _, user := range found {
			users[user.UserID] = user
		}
		if packages, err = service.UserRepository.PackageBadges(ctx, userIDs); err != nil {
			return nil, err
		}
	}

	responses := make([]model.TestimonialResponse, 0, len(testimonials))
	for _, testimonial := range testimonials {
		response := model.TestimonialResponse{
			TestimonialID:   testimonial.TestimonialID,
			UserID:          testimonial.UserID,
			Name:            testimonial.Name,
			Subtext:         testimonial.Subtext,
			Message:         testimonial.Message,
			PhotoURL:        testimonial.PhotoURL,
			DisplayPhotoURL: testimonial.PhotoURL,
			SortOrder:       testimonial.SortOrder,
			IsPublished:     testimonial.IsPublished,
			SubmittedByUser: testimonial.SubmittedByUser,
			Status:          testimonial.Status(),
			CreatedAt:       testimonial.CreatedAt,
			UpdatedAt:       testimonial.UpdatedAt,
		}
		if testimonial.UserID != nil {
			if user, ok := users[*testimonial.UserID]; ok {
				var pkg *model.PackageBadge
				if badge, ok := packages[user.UserID]; ok {
					pkg = &badge
				}
				if testimonial.SubmittedByUser && strings.TrimSpace(user.Name) != "" {
					// Written from the account: follow its current name.
					response.Name = user.Name
				}
				badges := UserBadgesOf(user, pkg)
				badges.ProfileMissing = nil
				response.Badges = &badges
				if response.DisplayPhotoURL == "" {
					response.DisplayPhotoURL = user.PictureURL
				}
				account := model.TestimonialAccount{UserID: user.UserID, Name: user.Name, Username: user.Username, PictureURL: user.PictureURL}
				if admin {
					account.Email = user.Email
				}
				response.Account = &account
			}
		}
		if !admin {
			// The public page needs no account ids.
			response.UserID, response.Account = nil, nil
		}
		responses = append(responses, response)
	}
	return responses, nil
}

func (service *TestimonialService) apply(ctx context.Context, testimonial *entity.Testimonial, request model.TestimonialRequest) error {
	request.Name = strings.TrimSpace(request.Name)
	request.Subtext = strings.TrimSpace(request.Subtext)
	request.Message = strings.TrimSpace(request.Message)
	request.PhotoURL = strings.TrimSpace(request.PhotoURL)
	switch {
	case request.Name == "" || len([]rune(request.Name)) > 100:
		return exception.BadRequestError{Message: "nama wajib diisi, maksimal 100 karakter"}
	case len([]rune(request.Subtext)) > 150:
		return exception.BadRequestError{Message: "keterangan maksimal 150 karakter"}
	case request.Message == "" || len([]rune(request.Message)) > 1000:
		return exception.BadRequestError{Message: "isi testimoni wajib diisi, maksimal 1000 karakter"}
	}
	if request.PhotoURL != "" && !strings.HasPrefix(request.PhotoURL, "/") {
		parsed, err := url.Parse(request.PhotoURL)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			return exception.BadRequestError{Message: "foto harus path web (diawali /) atau alamat http(s)"}
		}
	}

	testimonial.UserID = nil
	if strings.TrimSpace(request.UserID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(request.UserID))
		if err != nil {
			return exception.BadRequestError{Message: "akun tidak valid"}
		}
		if _, err := service.UserRepository.FindById(ctx, id.String()); err != nil {
			return exception.BadRequestError{Message: "akun tidak ditemukan"}
		}
		var taken int64
		if err := service.DB.WithContext(ctx).Model(&entity.Testimonial{}).
			Where("user_id = ? AND testimonial_id <> ?", id, testimonial.TestimonialID).Count(&taken).Error; err != nil {
			return err
		}
		if taken > 0 {
			return exception.BadRequestError{Message: "akun ini sudah punya testimoni lain"}
		}
		testimonial.UserID = &id
	}
	testimonial.Name = request.Name
	testimonial.Subtext = request.Subtext
	testimonial.Message = request.Message
	testimonial.PhotoURL = request.PhotoURL
	testimonial.SortOrder = request.SortOrder
	if request.IsPublished != nil {
		testimonial.IsPublished = *request.IsPublished
	}
	now := time.Now()
	testimonial.UpdatedAt = now
	// Every admin save is a review (approves or hides a pending one).
	testimonial.ReviewedAt = &now
	return nil
}

func (service *TestimonialService) Create(ctx context.Context, request model.TestimonialRequest) (entity.Testimonial, error) {
	testimonial := entity.Testimonial{IsPublished: true, CreatedAt: time.Now()}
	if err := service.apply(ctx, &testimonial, request); err != nil {
		return testimonial, err
	}
	err := service.DB.WithContext(ctx).Create(&testimonial).Error
	return testimonial, err
}

func (service *TestimonialService) find(ctx context.Context, id string) (entity.Testimonial, error) {
	var testimonial entity.Testimonial
	if _, err := uuid.Parse(id); err != nil {
		return testimonial, exception.NotFoundError{Message: "testimoni tidak ditemukan"}
	}
	err := service.DB.WithContext(ctx).Where("testimonial_id = ?", id).First(&testimonial).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return testimonial, exception.NotFoundError{Message: "testimoni tidak ditemukan"}
	}
	return testimonial, err
}

func (service *TestimonialService) Update(ctx context.Context, id string, request model.TestimonialRequest) (entity.Testimonial, error) {
	testimonial, err := service.find(ctx, id)
	if err != nil {
		return testimonial, err
	}
	before := testimonial.Status()
	if err := service.apply(ctx, &testimonial, request); err != nil {
		return testimonial, err
	}
	// Select("*") so a cleared user link or photo is saved too.
	if err = service.DB.WithContext(ctx).Model(&testimonial).Select("*").Omit("created_at").Updates(&testimonial).Error; err != nil {
		return testimonial, err
	}
	service.notifyReview(ctx, testimonial, before)
	return testimonial, nil
}

// notifyReview tells the participant when their testimonial is approved or
// declined.
func (service *TestimonialService) notifyReview(ctx context.Context, testimonial entity.Testimonial, before string) {
	if service.Notifier == nil || !testimonial.SubmittedByUser || testimonial.UserID == nil {
		return
	}
	after := testimonial.Status()
	switch {
	case after == entity.TestimonialPublished && before != entity.TestimonialPublished:
		service.Notifier.Notify(ctx, *testimonial.UserID, "Testimonimu sudah tampil",
			"Terima kasih! Testimonimu sudah disetujui dan tampil di halaman utama TELISIK.", "/testimoni", "info")
	case after == entity.TestimonialHidden && before == entity.TestimonialPending:
		service.Notifier.Notify(ctx, *testimonial.UserID, "Testimonimu belum bisa ditampilkan",
			"Testimonimu belum disetujui untuk tampil di halaman utama. Kamu bisa mengeditnya lalu mengirim ulang.", "/testimoni", "info")
	}
}

func (service *TestimonialService) Delete(ctx context.Context, id string) error {
	testimonial, err := service.find(ctx, id)
	if err != nil {
		return err
	}
	return service.DB.WithContext(ctx).Delete(&testimonial).Error
}

// Participant side: each account has at most one testimonial, which it can
// write, edit and remove. Name and photo come from the account. A new or
// edited testimonial waits for an admin to approve it in the CMS before it
// shows on the landing page.

const minMyTestimonialLength = 20

func (service *TestimonialService) findMine(ctx context.Context, userID uuid.UUID) (*entity.Testimonial, error) {
	var testimonial entity.Testimonial
	err := service.DB.WithContext(ctx).Where("user_id = ?", userID).First(&testimonial).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &testimonial, nil
}

func toMyTestimonial(testimonial *entity.Testimonial) *model.MyTestimonialResponse {
	if testimonial == nil {
		return nil
	}
	return &model.MyTestimonialResponse{
		TestimonialID: testimonial.TestimonialID,
		Name:          testimonial.Name,
		Subtext:       testimonial.Subtext,
		Message:       testimonial.Message,
		IsPublished:   testimonial.IsPublished,
		Status:        testimonial.Status(),
		CreatedAt:     testimonial.CreatedAt,
		UpdatedAt:     testimonial.UpdatedAt,
	}
}

// Mine returns the participant's testimonial, or nil when they have none.
func (service *TestimonialService) Mine(ctx context.Context, userID string) (*model.MyTestimonialResponse, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, exception.UnauthorizedError{Message: "Invalid or expired JWT"}
	}
	testimonial, err := service.findMine(ctx, id)
	if err != nil {
		return nil, err
	}
	return toMyTestimonial(testimonial), nil
}

// SaveMine creates or edits the participant's testimonial. A new one, or a
// changed one, goes back to the admin for approval and is not shown until
// then; the admin's order and photo are kept.
func (service *TestimonialService) SaveMine(ctx context.Context, userID string, request model.MyTestimonialRequest) (*model.MyTestimonialResponse, error) {
	user, err := service.UserRepository.FindById(ctx, userID)
	if err != nil {
		return nil, exception.UnauthorizedError{Message: "Invalid or expired JWT"}
	}
	message := strings.TrimSpace(request.Message)
	subtext := strings.Join(strings.Fields(request.Subtext), " ")
	switch length := len([]rune(message)); {
	case length < minMyTestimonialLength:
		return nil, exception.BadRequestError{Message: fmt.Sprintf("testimoni minimal %d karakter", minMyTestimonialLength)}
	case length > 1000:
		return nil, exception.BadRequestError{Message: "testimoni maksimal 1000 karakter"}
	case len([]rune(subtext)) > 150:
		return nil, exception.BadRequestError{Message: "keterangan maksimal 150 karakter"}
	}
	name := strings.TrimSpace(user.Name)
	if name == "" {
		name = user.Username
	}
	if runes := []rune(name); len(runes) > 100 {
		name = string(runes[:100])
	}

	now := time.Now()
	testimonial, err := service.findMine(ctx, user.UserID)
	if err != nil {
		return nil, err
	}
	if testimonial != nil {
		if testimonial.Message == message && testimonial.Subtext == subtext && testimonial.Name == name {
			return toMyTestimonial(testimonial), nil // nothing changed: keep its status
		}
		testimonial.Name, testimonial.Subtext, testimonial.Message, testimonial.UpdatedAt = name, subtext, message, now
		testimonial.IsPublished, testimonial.SubmittedByUser, testimonial.ReviewedAt = false, true, nil
		err = service.DB.WithContext(ctx).Model(testimonial).Updates(map[string]interface{}{
			"name": name, "subtext": subtext, "message": message, "updated_at": now,
			"is_published": false, "submitted_by_user": true, "reviewed_at": nil,
		}).Error
		return toMyTestimonial(testimonial), err
	}

	// New ones go after the existing list; the admin can reorder.
	var last struct{ Max *int }
	if err := service.DB.WithContext(ctx).Model(&entity.Testimonial{}).Select("MAX(sort_order) AS max").Scan(&last).Error; err != nil {
		return nil, err
	}
	order := 10
	if last.Max != nil {
		order = *last.Max + 10
	}
	userUUID := user.UserID
	testimonial = &entity.Testimonial{
		UserID: &userUUID, Name: name, Subtext: subtext, Message: message,
		SortOrder: order, IsPublished: false, SubmittedByUser: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := service.DB.WithContext(ctx).Create(testimonial).Error; err != nil {
		if existing, findErr := service.findMine(ctx, user.UserID); findErr == nil && existing != nil {
			// Sent twice at once: the other request already saved it.
			return toMyTestimonial(existing), nil
		}
		return nil, err
	}
	return toMyTestimonial(testimonial), nil
}

// DeleteMine removes the participant's testimonial, if any.
func (service *TestimonialService) DeleteMine(ctx context.Context, userID string) error {
	id, err := uuid.Parse(userID)
	if err != nil {
		return exception.UnauthorizedError{Message: "Invalid or expired JWT"}
	}
	return service.DB.WithContext(ctx).Where("user_id = ?", id).Delete(&entity.Testimonial{}).Error
}
