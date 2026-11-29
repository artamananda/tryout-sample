package controller

import (
	"mime/multipart"

	"github.com/artamananda/tryout-sample/internal/config"
	"github.com/artamananda/tryout-sample/internal/exception"
	"github.com/artamananda/tryout-sample/internal/middleware"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/artamananda/tryout-sample/internal/service"
	"github.com/gofiber/fiber/v2"
)

// LandingController serves the landing page's Galeri and TIM Telisik.
type LandingController struct {
	LandingService *service.LandingService
	config.Config
}

func NewLandingController(landingService *service.LandingService, config config.Config) *LandingController {
	return &LandingController{LandingService: landingService, Config: config}
}

func (controller LandingController) Route(app *fiber.App) {
	adminOnly := middleware.AuthenticateJWT([]string{middleware.RoleAdmin}, controller.Config)
	app.Get("/v1/api/public/gallery", controller.PublicGallery)
	app.Get("/v1/api/admin/gallery", adminOnly, controller.AdminGallery)
	app.Post("/v1/api/admin/gallery", adminOnly, controller.CreateGallery)
	app.Put("/v1/api/admin/gallery/:id", adminOnly, controller.UpdateGallery)
	app.Put("/v1/api/admin/gallery/:id/image", adminOnly, controller.UploadGalleryImage)
	app.Delete("/v1/api/admin/gallery/:id", adminOnly, controller.DeleteGallery)

	app.Get("/v1/api/public/team", controller.PublicTeam)
	app.Get("/v1/api/admin/team", adminOnly, controller.AdminTeam)
	app.Post("/v1/api/admin/team", adminOnly, controller.CreateMember)
	app.Put("/v1/api/admin/team/:id", adminOnly, controller.UpdateMember)
	app.Put("/v1/api/admin/team/:id/photo", adminOnly, controller.UploadMemberPhoto)
	app.Delete("/v1/api/admin/team/:id", adminOnly, controller.DeleteMember)
}

func formFile(c *fiber.Ctx) (*multipart.FileHeader, error) {
	file, err := c.FormFile("file")
	if err != nil {
		return nil, exception.BadRequestError{Message: "pilih foto terlebih dahulu"}
	}
	return file, nil
}

func listResult[T any](c *fiber.Ctx, items []T, err error) error {
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]interface{}{"count": len(items), "results": items})
}

// PublicGallery returns the published photos (with an image) in order.
// @Summary Landing gallery
// @Tags Landing
// @Produce json
// @Success 200 {object} model.GeneralResponse
// @Router /public/gallery [get]
func (controller LandingController) PublicGallery(c *fiber.Ctx) error {
	items, err := controller.LandingService.ListGallery(c.Context(), false)
	return listResult(c, items, err)
}

// AdminGallery returns every gallery photo.
// @Summary All gallery photos (admin)
// @Tags Landing
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/gallery [get]
func (controller LandingController) AdminGallery(c *fiber.Ctx) error {
	items, err := controller.LandingService.ListGallery(c.Context(), true)
	return listResult(c, items, err)
}

// CreateGallery adds a gallery entry; the photo is uploaded separately.
// @Summary Create a gallery entry (admin)
// @Tags Landing
// @Accept json
// @Produce json
// @Param request body model.GalleryItemRequest true "Gallery entry"
// @Security JWT
// @Success 201 {object} model.GeneralResponse
// @Router /admin/gallery [post]
func (controller LandingController) CreateGallery(c *fiber.Ctx) error {
	var request model.GalleryItemRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	item, err := controller.LandingService.CreateGallery(c.Context(), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusCreated, item)
}

// UpdateGallery edits a gallery entry.
// @Summary Update a gallery entry (admin)
// @Tags Landing
// @Accept json
// @Produce json
// @Param id path string true "Gallery ID"
// @Param request body model.GalleryItemRequest true "Gallery entry"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/gallery/{id} [put]
func (controller LandingController) UpdateGallery(c *fiber.Ctx) error {
	var request model.GalleryItemRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	item, err := controller.LandingService.UpdateGallery(c.Context(), c.Params("id"), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, item)
}

// UploadGalleryImage stores the photo in the bucket (gallery/<id>.<ext>).
// @Summary Upload a gallery photo (admin)
// @Tags Landing
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Gallery ID"
// @Param file formData file true "JPG, PNG or WEBP, max 4 MB"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/gallery/{id}/image [put]
func (controller LandingController) UploadGalleryImage(c *fiber.Ctx) error {
	file, err := formFile(c)
	if err != nil {
		return err
	}
	item, err := controller.LandingService.UploadGalleryImage(c.Context(), c.Params("id"), file)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, item)
}

// DeleteGallery removes a gallery entry.
// @Summary Delete a gallery entry (admin)
// @Tags Landing
// @Param id path string true "Gallery ID"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/gallery/{id} [delete]
func (controller LandingController) DeleteGallery(c *fiber.Ctx) error {
	if err := controller.LandingService.DeleteGallery(c.Context(), c.Params("id")); err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]bool{"deleted": true})
}

// PublicTeam returns the published team members in order.
// @Summary Landing team
// @Tags Landing
// @Produce json
// @Success 200 {object} model.GeneralResponse
// @Router /public/team [get]
func (controller LandingController) PublicTeam(c *fiber.Ctx) error {
	members, err := controller.LandingService.ListTeam(c.Context(), false)
	return listResult(c, members, err)
}

// AdminTeam returns every team member.
// @Summary All team members (admin)
// @Tags Landing
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/team [get]
func (controller LandingController) AdminTeam(c *fiber.Ctx) error {
	members, err := controller.LandingService.ListTeam(c.Context(), true)
	return listResult(c, members, err)
}

// CreateMember adds a team member; the photo is uploaded separately.
// @Summary Create a team member (admin)
// @Tags Landing
// @Accept json
// @Produce json
// @Param request body model.TeamMemberRequest true "Team member"
// @Security JWT
// @Success 201 {object} model.GeneralResponse
// @Router /admin/team [post]
func (controller LandingController) CreateMember(c *fiber.Ctx) error {
	var request model.TeamMemberRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	member, err := controller.LandingService.CreateMember(c.Context(), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusCreated, member)
}

// UpdateMember edits a team member.
// @Summary Update a team member (admin)
// @Tags Landing
// @Accept json
// @Produce json
// @Param id path string true "Member ID"
// @Param request body model.TeamMemberRequest true "Team member"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/team/{id} [put]
func (controller LandingController) UpdateMember(c *fiber.Ctx) error {
	var request model.TeamMemberRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	member, err := controller.LandingService.UpdateMember(c.Context(), c.Params("id"), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, member)
}

// UploadMemberPhoto stores the photo in the bucket (team/<id>.<ext>).
// @Summary Upload a team member photo (admin)
// @Tags Landing
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Member ID"
// @Param file formData file true "JPG, PNG or WEBP, max 4 MB"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/team/{id}/photo [put]
func (controller LandingController) UploadMemberPhoto(c *fiber.Ctx) error {
	file, err := formFile(c)
	if err != nil {
		return err
	}
	member, err := controller.LandingService.UploadMemberPhoto(c.Context(), c.Params("id"), file)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, member)
}

// DeleteMember removes a team member.
// @Summary Delete a team member (admin)
// @Tags Landing
// @Param id path string true "Member ID"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/team/{id} [delete]
func (controller LandingController) DeleteMember(c *fiber.Ctx) error {
	if err := controller.LandingService.DeleteMember(c.Context(), c.Params("id")); err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]bool{"deleted": true})
}
