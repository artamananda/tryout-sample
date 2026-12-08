package controller

import (
	"github.com/artamananda/tryout-sample/internal/config"
	"github.com/artamananda/tryout-sample/internal/middleware"
	"github.com/artamananda/tryout-sample/internal/model"
	"github.com/artamananda/tryout-sample/internal/service"
	"github.com/gofiber/fiber/v2"
)

type NotificationController struct {
	NotificationService *service.NotificationService
	config.Config
}

func NewNotificationController(notificationService *service.NotificationService, config config.Config) *NotificationController {
	return &NotificationController{NotificationService: notificationService, Config: config}
}

func (controller NotificationController) Route(app *fiber.App) {
	loggedIn := middleware.AuthenticateJWT([]string{middleware.RoleAdmin, middleware.RoleUser, middleware.RoleTutor}, controller.Config)
	adminOnly := middleware.AuthenticateJWT([]string{middleware.RoleAdmin}, controller.Config)

	app.Get("/v1/api/me/notifications", loggedIn, controller.List)
	app.Get("/v1/api/me/notifications/unread-count", loggedIn, controller.UnreadCount)
	app.Post("/v1/api/me/notifications/read-all", loggedIn, controller.MarkAllRead)
	app.Post("/v1/api/me/notifications/:id/read", loggedIn, controller.MarkRead)

	app.Get("/v1/api/admin/blasts", adminOnly, controller.ListBlasts)
	app.Post("/v1/api/admin/blasts/preview", adminOnly, controller.PreviewBlast)
	app.Post("/v1/api/admin/blasts/test-email", adminOnly, controller.TestEmail)
	app.Post("/v1/api/admin/blasts/preview-email", adminOnly, controller.PreviewEmail)
	app.Post("/v1/api/admin/blasts", adminOnly, controller.SendBlast)
	app.Get("/v1/api/admin/blasts/:id", adminOnly, controller.FindBlast)
}

// List returns the user's notifications, newest first, with the unread count.
// @Summary My notifications
// @Tags Notifications
// @Produce json
// @Param page query int false "Page"
// @Param limit query int false "Rows per page (max 50)"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /me/notifications [get]
func (controller NotificationController) List(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	result, err := controller.NotificationService.List(c.Context(), authUser.UserID, c.QueryInt("page", 1), c.QueryInt("limit", 20))
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, result)
}

// UnreadCount is polled by the bell icon.
// @Summary Unread notification count
// @Tags Notifications
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /me/notifications/unread-count [get]
func (controller NotificationController) UnreadCount(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	count, err := controller.NotificationService.UnreadCount(c.Context(), authUser.UserID)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]int64{"unread": count})
}

// MarkRead marks one notification as read.
// @Summary Mark a notification as read
// @Tags Notifications
// @Param id path string true "Notification ID"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /me/notifications/{id}/read [post]
func (controller NotificationController) MarkRead(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	if err := controller.NotificationService.MarkRead(c.Context(), authUser.UserID, c.Params("id")); err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]bool{"read": true})
}

// MarkAllRead marks every notification of the user as read.
// @Summary Mark all notifications as read
// @Tags Notifications
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /me/notifications/read-all [post]
func (controller NotificationController) MarkAllRead(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	if err := controller.NotificationService.MarkAllRead(c.Context(), authUser.UserID); err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]bool{"read": true})
}

// PreviewBlast counts the recipients of a blast before sending it.
// @Summary Count blast recipients (admin)
// @Tags Notifications
// @Accept json
// @Produce json
// @Param request body model.BlastRequest true "Blast"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/blasts/preview [post]
func (controller NotificationController) PreviewBlast(c *fiber.Ctx) error {
	var request model.BlastRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	result, err := controller.NotificationService.PreviewBlast(c.Context(), request)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, result)
}

// PreviewEmail returns the rendered blast email (subject and HTML).
// @Summary Preview a blast email (admin)
// @Tags Notifications
// @Accept json
// @Produce json
// @Param request body model.BlastRequest true "Blast"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/blasts/preview-email [post]
func (controller NotificationController) PreviewEmail(c *fiber.Ctx) error {
	var request model.BlastRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	subject, html := controller.NotificationService.PreviewEmail(request)
	return success(c, fiber.StatusOK, map[string]string{"subject": subject, "html": html})
}

// TestEmail sends the blast email to the admin's own address.
// @Summary Send a blast test email to me (admin)
// @Tags Notifications
// @Accept json
// @Produce json
// @Param request body model.BlastRequest true "Blast"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/blasts/test-email [post]
func (controller NotificationController) TestEmail(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	var request model.BlastRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	sentTo, err := controller.NotificationService.SendTestEmail(c.Context(), request, authUser.UserID)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]string{"sent_to": sentTo})
}

// SendBlast sends a message to many participants by web and/or email.
// @Summary Send a blast (admin)
// @Description Web notifications are created at once; emails go out in the background.
// @Tags Notifications
// @Accept json
// @Produce json
// @Param request body model.BlastRequest true "Blast"
// @Security JWT
// @Success 201 {object} model.GeneralResponse
// @Router /admin/blasts [post]
func (controller NotificationController) SendBlast(c *fiber.Ctx) error {
	authUser, err := requireAuthUser(c)
	if err != nil {
		return err
	}
	var request model.BlastRequest
	if err := parseBody(c, &request); err != nil {
		return err
	}
	blast, err := controller.NotificationService.SendBlast(c.Context(), request, authUser.UserID)
	if err != nil {
		return err
	}
	return success(c, fiber.StatusCreated, blast)
}

// ListBlasts lists the latest blasts with their delivery counts.
// @Summary Blast history (admin)
// @Tags Notifications
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/blasts [get]
func (controller NotificationController) ListBlasts(c *fiber.Ctx) error {
	blasts, err := controller.NotificationService.ListBlasts(c.Context(), c.QueryInt("limit", 50))
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, map[string]interface{}{"count": len(blasts), "results": blasts})
}

// FindBlast returns one blast, e.g. to follow the email progress.
// @Summary One blast (admin)
// @Tags Notifications
// @Produce json
// @Param id path string true "Blast ID"
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/blasts/{id} [get]
func (controller NotificationController) FindBlast(c *fiber.Ctx) error {
	blast, err := controller.NotificationService.FindBlast(c.Context(), c.Params("id"))
	if err != nil {
		return err
	}
	return success(c, fiber.StatusOK, blast)
}
