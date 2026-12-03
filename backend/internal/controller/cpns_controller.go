package controller

import (
	"errors"
	"strconv"
	"strings"

	"github.com/artamananda/tryout-sample/internal/config"
	"github.com/artamananda/tryout-sample/internal/middleware"
	"github.com/artamananda/tryout-sample/internal/service"
	"github.com/gofiber/fiber/v2"
)

// CPNSController serves the CPNS 2026 formation data and analytics.
type CPNSController struct {
	CPNSService *service.CPNSFormasiService
	config.Config
}

func NewCPNSController(cpnsService *service.CPNSFormasiService, config config.Config) *CPNSController {
	return &CPNSController{CPNSService: cpnsService, Config: config}
}

func (controller CPNSController) Route(app *fiber.App) {
	adminOnly := middleware.AuthenticateJWT([]string{middleware.RoleAdmin}, controller.Config)
	app.Get("/v1/api/public/cpns-2026/meta", controller.Meta)
	app.Get("/v1/api/public/cpns-2026/summary", controller.Summary)
	app.Get("/v1/api/public/cpns-2026/data", controller.Data)
	app.Get("/v1/api/public/cpns-2026/formasi/:index", controller.Detail)
	app.Get("/v1/api/admin/cpns-2026/status", adminOnly, controller.Status)
	app.Post("/v1/api/admin/cpns-2026/refresh", adminOnly, controller.Refresh)
}

func rawJSON(c *fiber.Ctx, body []byte) error {
	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
	return c.Send([]byte(`{"code":200,"message":"Success","payload":` + string(body) + `}`))
}

// Meta is the tiny request browsers make to check whether their saved copy
// is still current (compare version).
// @Summary CPNS 2026 data version
// @Tags CPNS
// @Produce json
// @Success 200 {object} model.GeneralResponse
// @Router /public/cpns-2026/meta [get]
func (controller CPNSController) Meta(c *fiber.Ctx) error {
	meta, err := controller.CPNSService.Meta()
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderCacheControl, "no-cache")
	return success(c, fiber.StatusOK, meta)
}

// Summary is the small overview for the landing page.
// @Summary CPNS 2026 overview
// @Tags CPNS
// @Produce json
// @Success 200 {object} model.GeneralResponse
// @Router /public/cpns-2026/summary [get]
func (controller CPNSController) Summary(c *fiber.Ctx) error {
	body, err := controller.CPNSService.Summary()
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderCacheControl, "public, max-age=300")
	return rawJSON(c, body)
}

// Data is every formation in compact form (see service.CPNSData). It is sent
// gzip-compressed, with the version as ETag so an unchanged copy costs a 304.
// @Summary CPNS 2026 formations (compact)
// @Tags CPNS
// @Produce json
// @Success 200 {object} service.CPNSData
// @Router /public/cpns-2026/data [get]
func (controller CPNSController) Data(c *fiber.Ctx) error {
	plain, gz, version, err := controller.CPNSService.Data()
	if err != nil {
		return err
	}
	etag := `"` + version + `"`
	c.Set(fiber.HeaderETag, etag)
	c.Set(fiber.HeaderCacheControl, "no-cache")
	c.Set(fiber.HeaderVary, fiber.HeaderAcceptEncoding)
	if match := c.Get(fiber.HeaderIfNoneMatch); match != "" && strings.Contains(match, version) {
		return c.SendStatus(fiber.StatusNotModified)
	}
	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
	if strings.Contains(c.Get(fiber.HeaderAcceptEncoding), "gzip") {
		c.Set(fiber.HeaderContentEncoding, "gzip")
		return c.Send(gz)
	}
	return c.Send(plain)
}

// Detail is one formation, opened: full location, job description and
// requirements. v is the version the browser has; a different one answers 409
// so the browser updates its copy first.
// @Summary CPNS 2026 formation detail
// @Tags CPNS
// @Produce json
// @Param index path int true "Row position in the data"
// @Param v query string false "Data version the browser has"
// @Success 200 {object} model.GeneralResponse
// @Router /public/cpns-2026/formasi/{index} [get]
func (controller CPNSController) Detail(c *fiber.Ctx) error {
	index, err := strconv.Atoi(c.Params("index"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "formasi tidak ditemukan")
	}
	detail, err := controller.CPNSService.Detail(index, c.Query("v"))
	if errors.Is(err, service.ErrCPNSVersion) {
		return fiber.NewError(fiber.StatusConflict, err.Error())
	}
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderCacheControl, "public, max-age=3600")
	return success(c, fiber.StatusOK, detail)
}

// Status shows when the data was last fetched, for the CMS.
// @Summary CPNS 2026 data status (admin)
// @Tags CPNS
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/cpns-2026/status [get]
func (controller CPNSController) Status(c *fiber.Ctx) error {
	return success(c, fiber.StatusOK, controller.CPNSService.Status())
}

// Refresh downloads the data from BKN now (takes ~10-30 seconds).
// @Summary Refresh CPNS 2026 data now (admin)
// @Tags CPNS
// @Produce json
// @Security JWT
// @Success 200 {object} model.GeneralResponse
// @Router /admin/cpns-2026/refresh [post]
func (controller CPNSController) Refresh(c *fiber.Ctx) error {
	status, err := controller.CPNSService.Refresh(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "gagal memperbarui: "+err.Error())
	}
	return success(c, fiber.StatusOK, status)
}
