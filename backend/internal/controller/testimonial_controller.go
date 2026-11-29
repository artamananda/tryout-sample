package controller

import (
	"github.com/artamananda/tryout-sample/internal/config"
	"github.com/artamananda/tryout-sample/internal/middleware"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/artamananda/tryout-sample/internal/service"
	"github.com/gofiber/fiber/v2"
)

type TestimonialController struct {
	TestimonialService *service.TestimonialService
	config.Config
}

func NewTestimonialController(testimonialService *service.TestimonialService, config config.Config) *TestimonialController {
	return &TestimonialController{TestimonialService: testimonialService, Config: config}
}

func (controller TestimonialController) Route(app *fiber.App) {
	adminOnly := middleware.AuthenticateJWT([]string{middleware.RoleAdmin}, controller.Config)
	participant := middleware.AuthenticateJWT([]string{middleware.RoleUser}, controller.Config)
	app.Get("/v1/api/public/testimonials", controller.PublicList)
	app.Get("/v1/api/me/testimonial", participant, controller.Mine)
	app.Put("/v1/api/me/testimonial", participant, controller.SaveMine)
	app.Delete("/v1/api/me/testimonial", participant, controller.DeleteMine)
	app.Get("/v1/api/admin/testimonials", adminOnly, controller.AdminList)
	app.Post("/v1/api/admin/testimonials", adminOnly, controller.Create)
	app.Put("/v1/api/admin/testimonials/:id", adminOnly, controller.Update)
	app.Delete("/v1/api/admin/testimonials/:id", adminOnly, controller.Delete)
}

// PublicList returns the published testimonials for the landing page.
// @Summary Landing-page testimonials
// @Tags Testimonials
// @Produce json
// @Success 200 {object} model.GeneralResponse
// @Router /public/testimonials [get]
func (controller TestimonialController) PublicList(c *fiber.Ctx) error {
	result, err := controller.TestimonialService.List(c.Context(), false)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]interface{}{"count": len(result), "results": result})
}

// AdminList returns every testimonial with its linked account.
// @Summary All testimonials (admin)
// @Tags Testimonials
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/testimonials [get]
func (controller TestimonialController) AdminList(c *fiber.Ctx) error {
	result, err := controller.TestimonialService.List(c.Context(), true)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]interface{}{"count": len(result), "results": result})
}

// Create adds a testimonial.
// @Summary Create a testimonial (admin)
// @Tags Testimonials
// @Accept json
// @Produce json
// @Param request body model.TestimonialRequest true "Testimonial"
// @Security JWT
// @Success 201 {object} model.GeneralResponse
// @Router /admin/testimonials [post]
func (controller TestimonialController) Create(c *fiber.Ctx) error {
	var request model.TestimonialRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	result, err := controller.TestimonialService.Create(c.Context(), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusCreated, result)
}

// Update replaces a testimonial's fields; an empty user_id unlinks the account.
// @Summary Update a testimonial (admin)
// @Tags Testimonials
// @Accept json
// @Produce json
// @Param id path string true "Testimonial ID"
// @Param request body model.TestimonialRequest true "Testimonial"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/testimonials/{id} [put]
func (controller TestimonialController) Update(c *fiber.Ctx) error {
	var request model.TestimonialRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	result, err := controller.TestimonialService.Update(c.Context(), c.Params("id"), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, result)
}

// Delete removes a testimonial.
// @Summary Delete a testimonial (admin)
// @Tags Testimonials
// @Param id path string true "Testimonial ID"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/testimonials/{id} [delete]
func (controller TestimonialController) Delete(c *fiber.Ctx) error {
	if err := controller.TestimonialService.Delete(c.Context(), c.Params("id")); err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]bool{"deleted": true})
}

// Mine returns the participant's own testimonial (null when none).
// @Summary My testimonial
// @Tags Testimonials
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /me/testimonial [get]
func (controller TestimonialController) Mine(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	result, err := controller.TestimonialService.Mine(c.Context(), authUser.UserID)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, result)
}

// SaveMine writes or edits the participant's testimonial; it shows on the
// landing page once an admin approves it.
// @Summary Write or edit my testimonial
// @Tags Testimonials
// @Accept json
// @Produce json
// @Param request body model.MyTestimonialRequest true "Testimonial"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /me/testimonial [put]
func (controller TestimonialController) SaveMine(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	var request model.MyTestimonialRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	result, err := controller.TestimonialService.SaveMine(c.Context(), authUser.UserID, request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, result)
}

// DeleteMine removes the participant's testimonial.
// @Summary Delete my testimonial
// @Tags Testimonials
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /me/testimonial [delete]
func (controller TestimonialController) DeleteMine(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	if err := controller.TestimonialService.DeleteMine(c.Context(), authUser.UserID); err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]bool{"deleted": true})
}
