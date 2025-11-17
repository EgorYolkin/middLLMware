package statushandler

import (
	"github.com/EgorYolkin/middLLMware/pkg/transport/http/response"
	"github.com/gofiber/fiber/v2"
)

type StatusHandler struct{}

func NewStatusHandler() *StatusHandler {
	return &StatusHandler{}
}

func (h *StatusHandler) GetStatus(c *fiber.Ctx) error {
	return response.JSON(c, fiber.StatusOK, true, fiber.Map{
		"status": "ok",
	}, "")
}
