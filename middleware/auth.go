package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"backend/utils"
)

func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"statusCode": fiber.StatusUnauthorized,
				"intCode":    "E01",
				"data":       "Falta token o formato incorrecto",
			})
		}

		// Extraer token después de "Bearer "
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		// Validar token
		token, err := utils.ValidarToken(tokenStr)
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"statusCode": fiber.StatusUnauthorized,
				"intCode":    "E02",
				"data": []fiber.Map{
					{
						"error": "Token inválido o expirado",
					},
				},
			})
		}

		// Guardar token en el contexto
		c.Locals("user", token)

		return c.Next()
	}
}
