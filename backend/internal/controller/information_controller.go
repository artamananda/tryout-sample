package controller

import (
	"github.com/artamananda/tryout-sample/internal/config"
	"github.com/artamananda/tryout-sample/internal/middleware"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/artamananda/tryout-sample/internal/service"
	"github.com/gofiber/fiber/v2"
)

type InformationController struct {
	InformationService *service.InformationService
	config.Config
}

func NewInformationController(informationService *service.InformationService, config config.Config) *InformationController {
	return &InformationController{InformationService: informationService, Config: config}
}

func (controller InformationController) Route(app *fiber.App) {
	adminOnly := middleware.AuthenticateJWT([]string{middleware.RoleAdmin}, controller.Config)
	app.Get("/v1/api/public/information", controller.PublicList)
	app.Get("/v1/api/public/information/:slug", controller.PublicDetail)
	app.Get("/v1/api/admin/information", adminOnly, controller.AdminList)
	app.Post("/v1/api/admin/information", adminOnly, controller.Create)
	app.Put("/v1/api/admin/information/:id", adminOnly, controller.Update)
	app.Delete("/v1/api/admin/information/:id", adminOnly, controller.Delete)
}

// PublicList returns the published documents for the Informasi page.
// @Summary Informasi page documents
// @Tags Information
// @Produce json
// @Success 200 {object} model.GeneralResponse
// @Router /public/information [get]
func (controller InformationController) PublicList(c *fiber.Ctx) error {
	result, err := controller.InformationService.List(c.Context(), false)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]interface{}{"count": len(result), "results": result})
}

// AdminList returns every document and the categories in use.
// @Summary All information documents (admin)
// @Tags Information
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/information [get]
func (controller InformationController) AdminList(c *fiber.Ctx) error {
	result, err := controller.InformationService.List(c.Context(), true)
	if err != nil {
		return err
	}
	categories, err := controller.InformationService.Categories(c.Context())
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]interface{}{"count": len(result), "results": result, "categories": categories})
}

// Create adds a document.
// @Summary Create an information document (admin)
// @Tags Information
// @Accept json
// @Produce json
// @Param request body model.InformationRequest true "Information"
// @Security JWT
// @Success 201 {object} model.GeneralResponse
// @Router /admin/information [post]
func (controller InformationController) Create(c *fiber.Ctx) error {
	var request model.InformationRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	result, err := controller.InformationService.Create(c.Context(), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusCreated, result)
}

// Update replaces a document's fields.
// @Summary Update an information document (admin)
// @Tags Information
// @Accept json
// @Produce json
// @Param id path string true "Information ID"
// @Param request body model.InformationRequest true "Information"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/information/{id} [put]
func (controller InformationController) Update(c *fiber.Ctx) error {
	var request model.InformationRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	result, err := controller.InformationService.Update(c.Context(), c.Params("id"), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, result)
}

// Delete removes a document.
// @Summary Delete an information document (admin)
// @Tags Information
// @Param id path string true "Information ID"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/information/{id} [delete]
func (controller InformationController) Delete(c *fiber.Ctx) error {
	if err := controller.InformationService.Delete(c.Context(), c.Params("id")); err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]bool{"deleted": true})
}

// PublicDetail returns one published document by its slug.
// @Summary Informasi document by slug
// @Tags Information
// @Produce json
// @Param slug path string true "Slug, e.g. rincian-formasi-cpns-2026"
// @Success 200 {object} model.GeneralResponse
// @Router /public/information/{slug} [get]
func (controller InformationController) PublicDetail(c *fiber.Ctx) error {
	post, err := controller.InformationService.FindPublished(c.Context(), c.Params("slug"))
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, post)
}
