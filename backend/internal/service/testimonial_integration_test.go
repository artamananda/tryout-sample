//go:build integration

// Run against a freshly migrated database:
//
//	TEST_DATABASE_URL=postgres://... go test -tags integration ./internal/service -run TestMyTestimonial
package service

import (
	"context"
	"os"
	"testing"

	"github.com/artamananda/tryout-sample/internal/entity"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/artamananda/tryout-sample/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestMyTestimonial(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	ctx := context.Background()
	userRepository := repository.NewUserRepository(db)
	service := &TestimonialService{DB: db, UserRepository: &userRepository, Notifier: &NotificationService{DB: db}}

	user := entity.User{UserID: uuid.New(), Username: "peserta." + uuid.NewString()[:6], Name: "Rina Peserta",
		Email: uuid.NewString()[:8] + "@example.com", Password: "x", Role: "user", PictureURL: "https://cdn/rina.png"}
	require.NoError(t, db.Create(&user).Error)
	id := user.UserID.String()

	mine, err := service.Mine(ctx, id)
	require.NoError(t, err)
	assert.Nil(t, mine, "no testimonial yet")

	_, err = service.SaveMine(ctx, id, model.MyTestimonialRequest{Message: "terlalu pendek"})
	assert.Error(t, err, "too short")

	saved, err := service.SaveMine(ctx, id, model.MyTestimonialRequest{Message: "  Tryout SKD di Telisik sangat membantu persiapan saya.  ", Subtext: " Peserta   SKD 2026 "})
	require.NoError(t, err)
	assert.Equal(t, "Rina Peserta", saved.Name)
	assert.Equal(t, "Peserta SKD 2026", saved.Subtext)
	assert.Equal(t, entity.TestimonialPending, saved.Status, "waits for approval")
	assert.False(t, saved.IsPublished)

	findPublic := func() *model.TestimonialResponse {
		list, err := service.List(ctx, false)
		require.NoError(t, err)
		for i := range list {
			if list[i].TestimonialID == saved.TestimonialID {
				return &list[i]
			}
		}
		return nil
	}
	assert.Nil(t, findPublic(), "not on the landing page before approval")

	approve := func(publish bool) {
		current, err := service.find(ctx, saved.TestimonialID.String())
		require.NoError(t, err)
		_, err = service.Update(ctx, saved.TestimonialID.String(), model.TestimonialRequest{
			Name: current.Name, Subtext: current.Subtext, Message: current.Message, UserID: id,
			SortOrder: current.SortOrder, IsPublished: &publish})
		require.NoError(t, err)
	}
	notifications := func() []entity.Notification {
		var rows []entity.Notification
		require.NoError(t, db.Where("user_id = ?", user.UserID).Order("created_at").Find(&rows).Error)
		return rows
	}

	approve(true)
	public := findPublic()
	require.NotNil(t, public, "on the landing page after approval")
	assert.Equal(t, "https://cdn/rina.png", public.DisplayPhotoURL, "account photo")
	assert.Nil(t, public.UserID, "no account id in public list")
	require.Len(t, notifications(), 1)
	assert.Equal(t, "Testimonimu sudah tampil", notifications()[0].Title)

	// Saving the same text again changes nothing.
	same, err := service.SaveMine(ctx, id, model.MyTestimonialRequest{Message: "Tryout SKD di Telisik sangat membantu persiapan saya.", Subtext: "Peserta SKD 2026"})
	require.NoError(t, err)
	assert.Equal(t, entity.TestimonialPublished, same.Status)

	// Editing sends it back for approval; the admin declines it.
	edited, err := service.SaveMine(ctx, id, model.MyTestimonialRequest{Message: "Pembahasannya lengkap dan rankingnya bikin semangat."})
	require.NoError(t, err)
	assert.Equal(t, saved.TestimonialID, edited.TestimonialID, "one testimonial per account")
	assert.Equal(t, entity.TestimonialPending, edited.Status)
	assert.Nil(t, findPublic(), "edited text is not shown before approval")
	approve(false)
	mine, err = service.Mine(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, entity.TestimonialHidden, mine.Status)
	require.Len(t, notifications(), 2)
	assert.Equal(t, "Testimonimu belum bisa ditampilkan", notifications()[1].Title)
	approve(true)

	// Renaming the account renames the testimonial.
	require.NoError(t, db.Model(&entity.User{}).Where("user_id = ?", user.UserID).Update("name", "Rina Putri").Error)
	assert.Equal(t, "Rina Putri", findPublic().Name)

	// The admin cannot link the account to a second testimonial.
	_, err = service.Create(ctx, model.TestimonialRequest{Name: "X", Message: "Testimoni lain dari admin", UserID: id})
	assert.ErrorContains(t, err, "sudah punya testimoni")

	require.NoError(t, service.DeleteMine(ctx, id))
	mine, err = service.Mine(ctx, id)
	require.NoError(t, err)
	assert.Nil(t, mine)
}
