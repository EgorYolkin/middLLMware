package requestidmiddleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const RequestIDKey = "request_id"
const RequestIDHeader = "X-Request-Id"

func middleware(c *fiber.Ctx) error {
	requestID := c.Get("X-Request-ID")

	if requestID == "" {
		requestID = uuid.New().String()
		c.Set("X-Request-ID", requestID)
	}

	c.Locals("request_id", requestID)
	return c.Next()
}

func RequestIDMiddleware() fiber.Handler {
	return middleware
}
