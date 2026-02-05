package app

import (
	httpfiber "github.com/agambondan/design-pattern/internal/adapter/inbound/httpfiber"
	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(app *fiber.App, handler *httpfiber.Handler) {
	handler.Register(app)
}
