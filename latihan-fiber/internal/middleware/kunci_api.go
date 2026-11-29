package middleware

import "github.com/gofiber/fiber/v3"

func KunciApi(kunciBenar string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if c.Get("X-Api-Key") != kunciBenar {
			return fiber.NewError(fiber.StatusUnauthorized, "API key tidak valid")
		}
		return c.Next()
	}
}
