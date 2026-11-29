package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/artamananda/tryout-sample/internal/entity"
	"github.com/artamananda/tryout-sample/internal/exception"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"
	"gorm.io/gorm"
)

const maxSlugLength = 80

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Slugify turns a title into a readable address part: lower case letters and
// digits joined by hyphens, accents removed ("Formasi CPNS 2026" ->
// "formasi-cpns-2026"), cut at a word boundary.
func Slugify(text string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFD.String(strings.ToLower(text)) {
		switch {
		case unicode.Is(unicode.Mn, r):
			// accent mark: drop it, keep the letter
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	slug := strings.Trim(b.String(), "-")
	if len(slug) > maxSlugLength {
		slug = slug[:maxSlugLength]
		if cut := strings.LastIndexByte(slug, '-'); cut > maxSlugLength/2 {
			slug = slug[:cut]
		}
		slug = strings.Trim(slug, "-")
	}
	return slug
}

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

// setSlug fills the post's slug: the one the admin typed, else (for a new
// post) one made from the title. An existing post keeps its slug unless the
// admin changes it, so links already sent keep working. Taken slugs get a
// number: "formasi-cpns", "formasi-cpns-2", ...
func (service *InformationService) setSlug(ctx context.Context, post *entity.InformationPost, requested string) error {
	requested = strings.TrimSpace(strings.ToLower(requested))
	if requested != "" {
		if len(requested) > maxSlugLength || !slugPattern.MatchString(requested) {
			return exception.BadRequestError{Message: "alamat hanya boleh huruf kecil, angka, dan tanda hubung (-), maksimal 80 karakter"}
		}
		if requested == post.Slug {
			return nil
		}
		if taken, err := service.slugTaken(ctx, requested, post.InformationID); err != nil {
			return err
		} else if taken {
			return exception.BadRequestError{Message: "alamat ini sudah dipakai informasi lain"}
		}
		post.Slug = requested
		return nil
	}
	if post.Slug != "" {
		return nil
	}
	base := Slugify(post.Title)
	if base == "" {
		base = "informasi"
	}
	for n := 1; ; n++ {
		candidate := base
		if n > 1 {
			suffix := fmt.Sprintf("-%d", n)
			candidate = strings.TrimRight(base[:min(len(base), maxSlugLength-len(suffix))], "-") + suffix
		}
		taken, err := service.slugTaken(ctx, candidate, post.InformationID)
		if err != nil {
			return err
		}
		if !taken {
			post.Slug = candidate
			return nil
		}
	}
}

func (service *InformationService) slugTaken(ctx context.Context, slug string, except uuid.UUID) (bool, error) {
	var count int64
	err := service.DB.WithContext(ctx).Model(&entity.InformationPost{}).
		Where("slug = ? AND information_id <> ?", slug, except).Count(&count).Error
	return count > 0, err
}

// FindPublished returns a published post by its slug.
func (service *InformationService) FindPublished(ctx context.Context, slug string) (entity.InformationPost, error) {
	var post entity.InformationPost
	err := service.DB.WithContext(ctx).Where("slug = ? AND is_published = TRUE", strings.ToLower(strings.TrimSpace(slug))).First(&post).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return post, exception.NotFoundError{Message: "informasi tidak ditemukan"}
	}
	return post, err
}

func (service *InformationService) Create(ctx context.Context, request model.InformationRequest) (entity.InformationPost, error) {
	post := entity.InformationPost{IsPublished: true, CreatedAt: time.Now()}
	if err := service.apply(&post, request); err != nil {
		return post, err
	}
	if err := service.setSlug(ctx, &post, request.Slug); err != nil {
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
	if err := service.setSlug(ctx, &post, request.Slug); err != nil {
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
