package ollamahandler

import (
	"github.com/EgorYolkin/middLLMware/internal/ollama"
	"github.com/EgorYolkin/middLLMware/pkg/transport/http/response"
	"github.com/gofiber/fiber/v2"
)

type OllamaHandler struct {
	oc OllamaClient
}

func NewOllamaHandler(oc ollama.Client) *OllamaHandler {
	return &OllamaHandler{
		oc: oc,
	}
}

func (h *OllamaHandler) GetOllamaStatus(c *fiber.Ctx) error {
	return response.JSON(c, fiber.StatusOK, true, fiber.Map{
		"ollama_status": "ok",
	}, "")
}
