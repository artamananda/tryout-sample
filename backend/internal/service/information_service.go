package service

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/artamananda/tryout-sample/internal/entity"
	"github.com/artamananda/tryout-sample/internal/exception"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// InformationService manages the documents on the web's Informasi page.
type InformationService struct {
	DB *gorm.DB
}

// List returns posts pinned first, then newest first. Public callers only
// get the published ones.
func (service *InformationService) List(ctx context.Context, admin bool) ([]entity.InformationPost, error) {
	var posts []entity.InformationPost
	query := service.DB.WithContext(ctx).Order("is_pinned DESC, published_at DESC, created_at DESC")
	if !admin {
		query = query.Where("is_published = TRUE")
	}
	err := query.Find(&posts).Error
	return posts, err
}

// Categories returns the categories already in use, for the CMS suggestions.
func (service *InformationService) Categories(ctx context.Context) ([]string, error) {
	var categories []string
	err := service.DB.WithContext(ctx).Model(&entity.InformationPost{}).
		Where("category <> ''").Distinct("category").Order("category").Pluck("category", &categories).Error
	return categories, err
}

func (service *InformationService) apply(post *entity.InformationPost, request model.InformationRequest) error {
	title := strings.Join(strings.Fields(request.Title), " ")
	category := strings.Join(strings.Fields(request.Category), " ")
	description := strings.TrimSpace(request.Description)
	link := strings.TrimSpace(request.LinkURL)
	label := strings.Join(strings.Fields(request.LinkLabel), " ")
	switch {
	case title == "" || len([]rune(title)) > 150:
		return exception.BadRequestError{Message: "judul wajib diisi, maksimal 150 karakter"}
	case len([]rune(category)) > 60:
		return exception.BadRequestError{Message: "kategori maksimal 60 karakter"}
	case len([]rune(description)) > 3000:
		return exception.BadRequestError{Message: "keterangan maksimal 3000 karakter"}
	case len([]rune(label)) > 60:
		return exception.BadRequestError{Message: "teks tombol maksimal 60 karakter"}
	}
	parsed, err := url.Parse(link)
	if link == "" || err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return exception.BadRequestError{Message: "link dokumen wajib berupa alamat http(s), mis. link Google Drive"}
	}

	now := time.Now()
	if strings.TrimSpace(request.PublishedAt) != "" {
		date, err := time.Parse(time.RFC3339, strings.TrimSpace(request.PublishedAt))
		if err != nil {
			return exception.BadRequestError{Message: "tanggal tidak valid"}
		}
		post.PublishedAt = date
	} else if post.PublishedAt.IsZero() {
		post.PublishedAt = now
	}
	post.Title, post.Category, post.Description, post.LinkURL, post.LinkLabel = title, category, description, link, label
	post.IsPinned = request.IsPinned
	if request.IsPublished != nil {
		post.IsPublished = *request.IsPublished
	}
	post.UpdatedAt = now
	return nil
}

func (service *InformationService) Create(ctx context.Context, request model.InformationRequest) (entity.InformationPost, error) {
	post := entity.InformationPost{IsPublished: true, CreatedAt: time.Now()}
	if err := service.apply(&post, request); err != nil {
		return post, err
	}
	err := service.DB.WithContext(ctx).Create(&post).Error
	return post, err
}

func (service *InformationService) find(ctx context.Context, id string) (entity.InformationPost, error) {
	var post entity.InformationPost
	if _, err := uuid.Parse(id); err != nil {
		return post, exception.NotFoundError{Message: "informasi tidak ditemukan"}
	}
	err := service.DB.WithContext(ctx).Where("information_id = ?", id).First(&post).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return post, exception.NotFoundError{Message: "informasi tidak ditemukan"}
	}
	return post, err
}

func (service *InformationService) Update(ctx context.Context, id string, request model.InformationRequest) (entity.InformationPost, error) {
	post, err := service.find(ctx, id)
	if err != nil {
		return post, err
	}
	if err := service.apply(&post, request); err != nil {
		return post, err
	}
	// Select("*") so cleared fields and false flags are saved too.
	err = service.DB.WithContext(ctx).Model(&post).Select("*").Omit("created_at").Updates(&post).Error
	return post, err
}

func (service *InformationService) Delete(ctx context.Context, id string) error {
	post, err := service.find(ctx, id)
	if err != nil {
		return err
	}
	return service.DB.WithContext(ctx).Delete(&post).Error
}
