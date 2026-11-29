package service

import (
	"context"
	"errors"
	"mime/multipart"
	"strconv"
	"strings"
	"time"

	"github.com/artamananda/tryout-sample/internal/entity"
	"github.com/artamananda/tryout-sample/internal/exception"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LandingService manages the landing page's Galeri and TIM Telisik.
type LandingService struct {
	DB *gorm.DB
	// Upload stores an image in the public bucket and returns its URL.
	Upload func(request model.UploadFileRequest) (string, error)
}

// MaxLandingImageSize is the largest photo the CMS may upload. Fiber rejects
// request bodies over 4 MB by default, so the photo limit sits just under it.
const MaxLandingImageSize = 4<<20 - 64<<10

var landingImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

func tidy(text string) string { return strings.Join(strings.Fields(text), " ") }

func parseLandingID(id string, what string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return parsed, exception.NotFoundError{Message: what + " tidak ditemukan"}
	}
	return parsed, nil
}

// uploadImage checks the file and stores it as <folder>/<id>.<ext>. The URL
// carries a version so a replaced photo is not served from cache.
func (service *LandingService) uploadImage(file *multipart.FileHeader, folder string, id uuid.UUID) (string, error) {
	if service.Upload == nil {
		return "", exception.BadRequestError{Message: "penyimpanan file belum dikonfigurasi"}
	}
	if file == nil {
		return "", exception.BadRequestError{Message: "pilih foto terlebih dahulu"}
	}
	contentType := strings.ToLower(strings.TrimSpace(strings.Split(file.Header.Get("Content-Type"), ";")[0]))
	ext, ok := landingImageTypes[contentType]
	if !ok {
		return "", exception.BadRequestError{Message: "foto harus berformat JPG, PNG, atau WEBP"}
	}
	if file.Size > MaxLandingImageSize {
		return "", exception.BadRequestError{Message: "ukuran foto maksimal 4 MB"}
	}
	url, err := service.Upload(model.UploadFileRequest{FileHeader: file, ContentType: contentType, FolderName: folder, FileName: id.String() + ext})
	if err != nil {
		return "", err
	}
	return url + "?v=" + strconv.FormatInt(time.Now().Unix(), 10), nil
}

// ---------- Galeri ----------

func (service *LandingService) ListGallery(ctx context.Context, admin bool) ([]entity.GalleryItem, error) {
	var items []entity.GalleryItem
	query := service.DB.WithContext(ctx).Order("sort_order ASC, created_at ASC")
	if !admin {
		query = query.Where("is_published = TRUE AND image_url <> ''")
	}
	err := query.Find(&items).Error
	return items, err
}

func (service *LandingService) findGallery(ctx context.Context, id string) (entity.GalleryItem, error) {
	var item entity.GalleryItem
	parsed, err := parseLandingID(id, "foto galeri")
	if err != nil {
		return item, err
	}
	err = service.DB.WithContext(ctx).Where("gallery_id = ?", parsed).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return item, exception.NotFoundError{Message: "foto galeri tidak ditemukan"}
	}
	return item, err
}

func applyGallery(item *entity.GalleryItem, request model.GalleryItemRequest) error {
	title := tidy(request.Title)
	if title == "" || len([]rune(title)) > 150 {
		return exception.BadRequestError{Message: "judul kegiatan wajib diisi, maksimal 150 karakter"}
	}
	item.Title, item.SortOrder = title, request.SortOrder
	if request.IsPublished != nil {
		item.IsPublished = *request.IsPublished
	}
	item.UpdatedAt = time.Now()
	return nil
}

func (service *LandingService) CreateGallery(ctx context.Context, request model.GalleryItemRequest) (entity.GalleryItem, error) {
	item := entity.GalleryItem{IsPublished: true, CreatedAt: time.Now()}
	if err := applyGallery(&item, request); err != nil {
		return item, err
	}
	err := service.DB.WithContext(ctx).Create(&item).Error
	return item, err
}

func (service *LandingService) UpdateGallery(ctx context.Context, id string, request model.GalleryItemRequest) (entity.GalleryItem, error) {
	item, err := service.findGallery(ctx, id)
	if err != nil {
		return item, err
	}
	if err := applyGallery(&item, request); err != nil {
		return item, err
	}
	err = service.DB.WithContext(ctx).Model(&item).Select("title", "sort_order", "is_published", "updated_at").Updates(&item).Error
	return item, err
}

func (service *LandingService) UploadGalleryImage(ctx context.Context, id string, file *multipart.FileHeader) (entity.GalleryItem, error) {
	item, err := service.findGallery(ctx, id)
	if err != nil {
		return item, err
	}
	url, err := service.uploadImage(file, "gallery", item.GalleryID)
	if err != nil {
		return item, err
	}
	item.ImageURL, item.UpdatedAt = url, time.Now()
	err = service.DB.WithContext(ctx).Model(&item).Select("image_url", "updated_at").Updates(&item).Error
	return item, err
}

func (service *LandingService) DeleteGallery(ctx context.Context, id string) error {
	item, err := service.findGallery(ctx, id)
	if err != nil {
		return err
	}
	return service.DB.WithContext(ctx).Delete(&item).Error
}

// ---------- Tim ----------

func (service *LandingService) ListTeam(ctx context.Context, admin bool) ([]entity.TeamMember, error) {
	var members []entity.TeamMember
	query := service.DB.WithContext(ctx).Order("sort_order ASC, created_at ASC")
	if !admin {
		query = query.Where("is_published = TRUE")
	}
	err := query.Find(&members).Error
	return members, err
}

func (service *LandingService) findMember(ctx context.Context, id string) (entity.TeamMember, error) {
	var member entity.TeamMember
	parsed, err := parseLandingID(id, "anggota tim")
	if err != nil {
		return member, err
	}
	err = service.DB.WithContext(ctx).Where("member_id = ?", parsed).First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return member, exception.NotFoundError{Message: "anggota tim tidak ditemukan"}
	}
	return member, err
}

func applyMember(member *entity.TeamMember, request model.TeamMemberRequest) error {
	name, job, university := tidy(request.Name), tidy(request.Job), tidy(request.University)
	switch {
	case name == "" || len([]rune(name)) > 100:
		return exception.BadRequestError{Message: "nama wajib diisi, maksimal 100 karakter"}
	case len([]rune(job)) > 100:
		return exception.BadRequestError{Message: "peran maksimal 100 karakter"}
	case len([]rune(university)) > 150:
		return exception.BadRequestError{Message: "kampus/instansi maksimal 150 karakter"}
	}
	member.Name, member.Job, member.University, member.SortOrder = name, job, university, request.SortOrder
	if request.IsPublished != nil {
		member.IsPublished = *request.IsPublished
	}
	member.UpdatedAt = time.Now()
	return nil
}

func (service *LandingService) CreateMember(ctx context.Context, request model.TeamMemberRequest) (entity.TeamMember, error) {
	member := entity.TeamMember{IsPublished: true, CreatedAt: time.Now()}
	if err := applyMember(&member, request); err != nil {
		return member, err
	}
	err := service.DB.WithContext(ctx).Create(&member).Error
	return member, err
}

func (service *LandingService) UpdateMember(ctx context.Context, id string, request model.TeamMemberRequest) (entity.TeamMember, error) {
	member, err := service.findMember(ctx, id)
	if err != nil {
		return member, err
	}
	if err := applyMember(&member, request); err != nil {
		return member, err
	}
	err = service.DB.WithContext(ctx).Model(&member).Select("name", "job", "university", "sort_order", "is_published", "updated_at").Updates(&member).Error
	return member, err
}

func (service *LandingService) UploadMemberPhoto(ctx context.Context, id string, file *multipart.FileHeader) (entity.TeamMember, error) {
	member, err := service.findMember(ctx, id)
	if err != nil {
		return member, err
	}
	url, err := service.uploadImage(file, "team", member.MemberID)
	if err != nil {
		return member, err
	}
	member.PhotoURL, member.UpdatedAt = url, time.Now()
	err = service.DB.WithContext(ctx).Model(&member).Select("photo_url", "updated_at").Updates(&member).Error
	return member, err
}

func (service *LandingService) DeleteMember(ctx context.Context, id string) error {
	member, err := service.findMember(ctx, id)
	if err != nil {
		return err
	}
	return service.DB.WithContext(ctx).Delete(&member).Error
}
