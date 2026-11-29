//go:build integration

// Run against a freshly migrated database:
//
//	TEST_DATABASE_URL=postgres://... go test -tags integration ./internal/service -run TestLanding
package service

import (
	"context"
	"mime/multipart"
	"net/textproto"
	"os"
	"strings"
	"testing"

	"github.com/artamananda/tryout-sample/internal/entity"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func fakeFile(contentType string, size int64) *multipart.FileHeader {
	header := textproto.MIMEHeader{}
	header.Set("Content-Type", contentType)
	return &multipart.FileHeader{Filename: "foto.any", Header: header, Size: size}
}

func TestLandingGalleryAndTeam(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	ctx := context.Background()

	var uploaded []model.UploadFileRequest
	service := &LandingService{DB: db, Upload: func(request model.UploadFileRequest) (string, error) {
		uploaded = append(uploaded, request)
		return "https://cdn.test/" + request.FolderName + "/" + request.FileName, nil
	}}

	// Gallery: an entry without a photo stays off the landing page.
	item, err := service.CreateGallery(ctx, model.GalleryItemRequest{Title: "  Tryout   Akbar  ", SortOrder: 10})
	require.NoError(t, err)
	assert.Equal(t, "Tryout Akbar", item.Title)
	public, err := service.ListGallery(ctx, false)
	require.NoError(t, err)
	assert.Empty(t, public, "no photo yet, not public")

	_, err = service.UploadGalleryImage(ctx, item.GalleryID.String(), fakeFile("application/pdf", 1000))
	assert.ErrorContains(t, err, "JPG, PNG, atau WEBP")
	_, err = service.UploadGalleryImage(ctx, item.GalleryID.String(), fakeFile("image/jpeg", MaxLandingImageSize+1))
	assert.ErrorContains(t, err, "maksimal 4 MB")
	assert.Empty(t, uploaded, "rejected files are never uploaded")

	item, err = service.UploadGalleryImage(ctx, item.GalleryID.String(), fakeFile("image/jpeg", 200_000))
	require.NoError(t, err)
	require.Len(t, uploaded, 1)
	assert.Equal(t, "gallery", uploaded[0].FolderName)
	assert.Equal(t, item.GalleryID.String()+".jpg", uploaded[0].FileName)
	assert.True(t, strings.HasPrefix(item.ImageURL, "https://cdn.test/gallery/"+item.GalleryID.String()+".jpg?v="), item.ImageURL)
	public, err = service.ListGallery(ctx, false)
	require.NoError(t, err)
	assert.Len(t, public, 1)

	// Editing the title keeps the photo.
	hidden := false
	item, err = service.UpdateGallery(ctx, item.GalleryID.String(), model.GalleryItemRequest{Title: "Tryout Akbar 2026", SortOrder: 5, IsPublished: &hidden})
	require.NoError(t, err)
	var stored entity.GalleryItem
	require.NoError(t, db.Where("gallery_id = ?", item.GalleryID).First(&stored).Error)
	assert.NotEmpty(t, stored.ImageURL, "photo kept")
	public, _ = service.ListGallery(ctx, false)
	assert.Empty(t, public, "unpublished")
	_, err = service.CreateGallery(ctx, model.GalleryItemRequest{Title: " "})
	assert.Error(t, err)

	// Team: shown without a photo (the web uses a default picture).
	member, err := service.CreateMember(ctx, model.TeamMemberRequest{Name: "Rina", Job: "Mentor", University: "Universitas Sriwijaya", SortOrder: 10})
	require.NoError(t, err)
	team, err := service.ListTeam(ctx, false)
	require.NoError(t, err)
	assert.Len(t, team, 1)
	member, err = service.UploadMemberPhoto(ctx, member.MemberID.String(), fakeFile("image/png", 50_000))
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(member.PhotoURL, "https://cdn.test/team/"+member.MemberID.String()+".png?v="))
	member, err = service.UpdateMember(ctx, member.MemberID.String(), model.TeamMemberRequest{Name: "Rina Putri", Job: "Mentor", SortOrder: 10})
	require.NoError(t, err)
	var storedMember entity.TeamMember
	require.NoError(t, db.Where("member_id = ?", member.MemberID).First(&storedMember).Error)
	assert.Equal(t, "Rina Putri", storedMember.Name)
	assert.NotEmpty(t, storedMember.PhotoURL, "photo kept")

	require.NoError(t, service.DeleteMember(ctx, member.MemberID.String()))
	require.NoError(t, service.DeleteGallery(ctx, item.GalleryID.String()))
	assert.Error(t, service.DeleteGallery(ctx, "not-a-uuid"))
}
