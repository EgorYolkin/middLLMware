package response

import (
	"github.com/gofiber/fiber/v2"
)

// JSONResponse default API response
// @name JSONResponse
// @Description default JSON-response
type JSONResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data" swaggertype:"object"`
	Error     string      `json:"error"`
	RequestID string      `json:"request_id"`
}

func JSON(
	c *fiber.Ctx,
	status int,
	success bool,
	data interface{},
	err string,
) error {
	requestID := getRequestID(c)

	return c.Status(status).JSON(JSONResponse{
		Success:   success,
		Data:      data,
		Error:     err,
		RequestID: requestID,
	})
}

func getRequestID(c *fiber.Ctx) string {
	if id := c.Locals("request_id"); id != nil {
		if strID, ok := id.(string); ok {
			return strID
		}
	}

	if id := c.Get("X-Request-ID"); id != "" {
		return id
	}

	return ""
}
