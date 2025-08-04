package handlers

import (
	"context"
	"backend/config"
	"backend/models"
	"time"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

// GET /users
func GetUsers(c *fiber.Ctx) error {
	rws, err := config.Conn.Query(context.Background(), `
		SELECT usuario_id, nombre, app, apm, email, password, telefono, direccion,
		       fecha_nacimiento, nacionalidad, rol_id, fecha_registro, estado_us
		FROM usuarios WHERE estado_us != 'inactivo'`)
	if err != nil {
		return errorResponse(c, err)
	}
	defer rws.Close()

	var users []models.User
	for rws.Next() {
		var u models.User
		err := rws.Scan(
			&u.UsuarioID, &u.Nombre, &u.App, &u.Apm, &u.Email, &u.Password, &u.Telefono,
			&u.Direccion, &u.FechaNacimiento, &u.Nacionalidad, &u.RolID, &u.FechaRegistro, &u.EstadoUs,
		)
		if err != nil {
			return errorResponse(c, err)
		}
		users = append(users, u)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": "201",
		"intCode":    "S01",
		"data": []fiber.Map{{
			"Users": users,
		}},
	})
}

// GET /users/:id
func GetUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var u models.User
	err := config.Conn.QueryRow(context.Background(), `
		SELECT usuario_id, nombre, app, apm, email, password, telefono, direccion,
		       fecha_nacimiento, nacionalidad, rol_id, fecha_registro, estado_us
		FROM usuarios WHERE usuario_id = $1`, id).
		Scan(
			&u.UsuarioID, &u.Nombre, &u.App, &u.Apm, &u.Email, &u.Password, &u.Telefono,
			&u.Direccion, &u.FechaNacimiento, &u.Nacionalidad, &u.RolID, &u.FechaRegistro, &u.EstadoUs,
		)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"statusCode": fiber.StatusNotFound,
			"intCode":    "E01",
			"data": []fiber.Map{{
				"error": "Usuario no encontrado",
			}},
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": "201",
		"intCode":    "S01",
		"data": []fiber.Map{{
			"User": u,
		}},
	})
}

// PUT /users/:id
func UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var u models.UserInput
	if err := c.BodyParser(&u); err != nil {
		return parseError(c)
	}

	query := "UPDATE usuarios SET "
	args := []interface{}{}
	argIndex := 1

	if u.Nombre != "" {
		query += fmt.Sprintf("nombre=$%d, ", argIndex)
		args = append(args, u.Nombre)
		argIndex++
	}
	if u.App != "" {
		query += fmt.Sprintf("app=$%d, ", argIndex)
		args = append(args, u.App)
		argIndex++
	}
	if u.Apm != "" {
		query += fmt.Sprintf("apm=$%d, ", argIndex)
		args = append(args, u.Apm)
		argIndex++
	}
	if u.Email != "" {
		query += fmt.Sprintf("email=$%d, ", argIndex)
		args = append(args, u.Email)
		argIndex++
	}
	if u.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return encryptionError(c)
		}
		query += fmt.Sprintf("password=$%d, ", argIndex)
		args = append(args, string(hash))
		argIndex++
	}
	if u.Telefono != "" {
		query += fmt.Sprintf("telefono=$%d, ", argIndex)
		args = append(args, u.Telefono)
		argIndex++
	}
	if u.Direccion != "" {
		query += fmt.Sprintf("direccion=$%d, ", argIndex)
		args = append(args, u.Direccion)
		argIndex++
	}
	if u.FechaNacimiento != "" {
		nac, err := time.Parse("02/01/2006", u.FechaNacimiento)
		if err != nil {
			return dateFormatError(c)
		}
		query += fmt.Sprintf("fecha_nacimiento=$%d, ", argIndex)
		args = append(args, nac)
		argIndex++
	}
	if u.Nacionalidad != "" {
		query += fmt.Sprintf("nacionalidad=$%d, ", argIndex)
		args = append(args, u.Nacionalidad)
		argIndex++
	}
	if u.EstadoUs != "" {
		query += fmt.Sprintf("estado_us=$%d, ", argIndex)
		args = append(args, u.EstadoUs)
		argIndex++
	}
	if u.RolID != 0 {
		query += fmt.Sprintf("rol_id=$%d, ", argIndex)
		args = append(args, u.RolID)
		argIndex++
	}

	if len(args) == 0 {
		return noFieldsToUpdate(c)
	}

	query = query[:len(query)-2] // remove trailing comma
	query += fmt.Sprintf(" WHERE usuario_id=$%d", argIndex)
	args = append(args, id)

	_, err := config.Conn.Exec(context.Background(), query, args...)
	if err != nil {
		return errorResponse(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": "201",
		"intCode":    "S01",
		"data": []fiber.Map{{
			"message": "Usuario actualizado correctamente",
		}},
	})
}

// DELETE /users/:id
func DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	_, err := config.Conn.Exec(context.Background(), `
		UPDATE usuarios SET estado_us='inactivo' WHERE usuario_id=$1`, id)
	if err != nil {
		return errorResponse(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": "201",
		"intCode":    "S01",
		"data": []fiber.Map{{
			"message": "Usuario eliminado correctamente",
		}},
	})
}

// Helpers
func errorResponse(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"statusCode": fiber.StatusInternalServerError,
		"intCode":    "E02",
		"data": []fiber.Map{{"error": err.Error()}},
	})
}

func parseError(c *fiber.Ctx) error {
	return c.Status(400).JSON(fiber.Map{
		"statusCode": 400,
		"intCode":    "W01",
		"data": []fiber.Map{{"error": "Error al parsear entrada"}},
	})
}

func dateFormatError(c *fiber.Ctx) error {
	return c.Status(400).JSON(fiber.Map{
		"statusCode": 400,
		"intCode":    "W01",
		"data": []fiber.Map{{"error": "Formato de fecha inválido. Usa dd/mm/yyyy"}},
	})
}

func encryptionError(c *fiber.Ctx) error {
	return c.Status(500).JSON(fiber.Map{
		"statusCode": 500,
		"intCode":    "E03",
		"data": []fiber.Map{{"error": "No se pudo encriptar la contraseña"}},
	})
}

func noFieldsToUpdate(c *fiber.Ctx) error {
	return c.Status(400).JSON(fiber.Map{
		"statusCode": 400,
		"intCode":    "W02",
		"data": []fiber.Map{{"error": "No se enviaron campos para actualizar"}},
	})
}
