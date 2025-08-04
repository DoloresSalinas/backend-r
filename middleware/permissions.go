package middleware

import (
	"backend/config"
	"backend/utils"
	"context" 
	"log"
	"strings"
	"fmt"

	"github.com/gofiber/fiber/v2"
)


func Authorize(requiredPermission string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, err := utils.ExtractUserIDFromToken(c)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"statusCode": fiber.StatusUnauthorized,
				"intCode":    "E01",
				"data":       "Token inválido",
			})
		}

		var rolID int
		err = config.Conn.QueryRow(context.Background(), `
			SELECT rol_id FROM usuarios WHERE usuario_id = $1
		`, userID).Scan(&rolID)
		if err != nil {
			log.Println("Error al obtener rol:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"statusCode": fiber.StatusInternalServerError,
				"intCode":    "E02",
				"data":       "Error al obtener rol",
			})
		}

		var permisos []string
		err = config.Conn.QueryRow(context.Background(), `
			SELECT permisos FROM roles WHERE rol_id = $1
		`, rolID).Scan(&permisos)
		if err != nil {
			log.Println("Error obteniendo permisos:", err)
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"statusCode": fiber.StatusForbidden,
				"intCode":    "E03",
				"data":       "Permisos no encontrados para el rol",
			})
		}

		// Validar si tiene el permiso
		hasPermission := false
		for _, permiso := range permisos {
			if strings.EqualFold(permiso, requiredPermission) {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"statusCode": fiber.StatusForbidden,
				"intCode":    "E04",
				"data":       "No tienes permiso para esta acción",
			})
		}

		//   Si el usuario es paciente (rol_id == 3), solo puede acceder a su propio recurso
		if rolID == 1 && requiredPermission == "GetUser" {
			paramID := c.Params("id")
			if paramID != fmt.Sprintf("%d", userID) {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"statusCode": fiber.StatusForbidden,
					"intCode":    "E05",
					"data":       "Solo puedes acceder a tu propia información",
				})
			}
		}

		return c.Next()
	}
}
