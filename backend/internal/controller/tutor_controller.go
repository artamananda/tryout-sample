package controller

import (
	"github.com/artamananda/tryout-sample/internal/config"
	"github.com/artamananda/tryout-sample/internal/middleware"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/artamananda/tryout-sample/internal/service"
	"github.com/gofiber/fiber/v2"
)

// TutorController: admins manage tutors; tutors see the discussion of the
// tryouts in their programs.
type TutorController struct {
	TutorService *service.TutorService
	config.Config
}

func NewTutorController(tutorService *service.TutorService, config config.Config) *TutorController {
	return &TutorController{TutorService: tutorService, Config: config}
}

func (controller TutorController) Route(app *fiber.App) {
	adminOnly := middleware.AuthenticateJWT([]string{middleware.RoleAdmin}, controller.Config)
	tutor := middleware.AuthenticateJWT([]string{middleware.RoleTutor}, controller.Config)
	tutorOrAdmin := middleware.AuthenticateJWT([]string{middleware.RoleTutor, middleware.RoleAdmin}, controller.Config)

	app.Get("/v1/api/admin/tutors", adminOnly, controller.List)
	app.Post("/v1/api/admin/tutors", adminOnly, controller.Create)
	app.Post("/v1/api/admin/tutors/promote", adminOnly, controller.Promote)
	app.Put("/v1/api/admin/tutors/:id/programs", adminOnly, controller.SetPrograms)
	app.Put("/v1/api/admin/tutors/:id/password", adminOnly, controller.ResetPassword)
	app.Delete("/v1/api/admin/tutors/:id", adminOnly, controller.Revoke)

	app.Get("/v1/api/tutor/programs", tutor, controller.MyPrograms)
	app.Get("/v1/api/tutor/tryouts/:id/review", tutorOrAdmin, controller.Review)
}

// List returns every tutor with their programs.
// @Summary Tutors (admin)
// @Tags Tutors
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/tutors [get]
func (controller TutorController) List(c *fiber.Ctx) error {
	result, err := controller.TutorService.List(c.Context())
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]interface{}{"count": len(result), "results": result})
}

// Create makes a new tutor account.
// @Summary Create a tutor account (admin)
// @Tags Tutors
// @Accept json
// @Produce json
// @Param request body model.CreateTutorRequest true "Tutor"
// @Security JWT
// @Success 201 {object} model.GeneralResponse
// @Router /admin/tutors [post]
func (controller TutorController) Create(c *fiber.Ctx) error {
	var request model.CreateTutorRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	result, err := controller.TutorService.Create(c.Context(), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusCreated, result)
}

// Promote turns an existing participant account into a tutor.
// @Summary Make an existing account a tutor (admin)
// @Tags Tutors
// @Accept json
// @Produce json
// @Param request body model.PromoteTutorRequest true "Account and programs"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/tutors/promote [post]
func (controller TutorController) Promote(c *fiber.Ctx) error {
	var request model.PromoteTutorRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	result, err := controller.TutorService.Promote(c.Context(), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, result)
}

// SetPrograms replaces the programs a tutor teaches.
// @Summary Set a tutor's programs (admin)
// @Tags Tutors
// @Accept json
// @Produce json
// @Param id path string true "Tutor user ID"
// @Param request body model.TutorProgramsRequest true "Programs"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/tutors/{id}/programs [put]
func (controller TutorController) SetPrograms(c *fiber.Ctx) error {
	var request model.TutorProgramsRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	result, err := controller.TutorService.SetPrograms(c.Context(), c.Params("id"), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, result)
}

// ResetPassword sets a new password for a tutor.
// @Summary Reset a tutor's password (admin)
// @Tags Tutors
// @Accept json
// @Produce json
// @Param id path string true "Tutor user ID"
// @Param request body model.TutorPasswordRequest true "New password"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/tutors/{id}/password [put]
func (controller TutorController) ResetPassword(c *fiber.Ctx) error {
	var request model.TutorPasswordRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	if err := controller.TutorService.ResetPassword(c.Context(), c.Params("id"), request); err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]bool{"updated": true})
}

// Revoke turns a tutor back into a participant account.
// @Summary Revoke tutor access (admin)
// @Tags Tutors
// @Param id path string true "Tutor user ID"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/tutors/{id} [delete]
func (controller TutorController) Revoke(c *fiber.Ctx) error {
	if err := controller.TutorService.Revoke(c.Context(), c.Params("id")); err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]bool{"revoked": true})
}

// MyPrograms lists the tutor's programs and their tryouts.
// @Summary My programs (tutor)
// @Tags Tutors
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /tutor/programs [get]
func (controller TutorController) MyPrograms(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	result, err := controller.TutorService.MyPrograms(c.Context(), authUser.UserID)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, result)
}

// Review is the full discussion of a tryout with answer statistics.
// @Summary Tryout discussion (tutor)
// @Tags Tutors
// @Produce json
// @Param id path string true "Tryout ID"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /tutor/tryouts/{id}/review [get]
func (controller TutorController) Review(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	result, err := controller.TutorService.Review(c.Context(), authUser, c.Params("id"))
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, result)
}
