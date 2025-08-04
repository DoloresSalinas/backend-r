package handlers

import (
	"context"
	"time"
	"backend/config"
	"backend/models"
	"fmt"
	"log" 
    "github.com/jackc/pgx/v5"

	"github.com/gofiber/fiber/v2"
)

// GET /sections
func GetApartados(c *fiber.Ctx) error {
	rows, err := config.Conn.Query(context.Background(), `
		SELECT apartado_id, lector_id, libro_id, fecha_apartado, fecha_devolucion, estado_a
		FROM apartados WHERE estado_a != 'inactivo'`)
	if err != nil {
		return errorResponse(c, err)
	}
	defer rows.Close()

	var apartados []models.Section
	for rows.Next() {
		var a models.Section
		err := rows.Scan(&a.ApartadoID, &a.LectorID, &a.LibroID, &a.FechaApartado, &a.FechaDevolucion, &a.EstadoA)
		if err != nil {
			return errorResponse(c, err)
		}
		apartados = append(apartados, a)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": "200",
		"intCode":    "S01",
		"data": fiber.Map{
			"apartados": apartados,
		},
	})
}

// GET /sections/:id
func GetApartado(c *fiber.Ctx) error {
	id := c.Params("id")
	var a models.Section

	err := config.Conn.QueryRow(context.Background(), `
		SELECT apartado_id, lector_id, libro_id, fecha_apartado, fecha_devolucion, estado_a
		FROM apartados WHERE apartado_id = $1 AND estado_a != 'cancelado'`, id).
		Scan(&a.ApartadoID, &a.LectorID, &a.LibroID, &a.FechaApartado, &a.FechaDevolucion, &a.EstadoA)

	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"statusCode": fiber.StatusNotFound,
			"intCode":    "E01",
			"data":       []fiber.Map{{"error": "Apartado no encontrado"}},
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": "200",
		"intCode":    "S01",
		"data": fiber.Map{"apartado": a},
	})
}

// GET /sections/:id
func GetApartadoUser(c *fiber.Ctx) error {
    libroID := c.Params("libro_id")   // lo recibes por query param ?libro_id=xxx
    lectorID := c.Params("lector_id") // idem para lector_id

    if libroID == "" || lectorID == "" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "statusCode": fiber.StatusBadRequest,
            "intCode":    "E02",
            "data":       []fiber.Map{{"error": "Parámetros libro_id y lector_id son requeridos"}},
        })
    }

    var a models.Section

    err := config.Conn.QueryRow(context.Background(), `
        SELECT apartado_id, lector_id, libro_id, fecha_apartado, fecha_devolucion, estado_a
        FROM apartados 
        WHERE libro_id = $1 AND lector_id = $2 AND estado_a = 'apartado' LIMIT 1`,
        libroID, lectorID).
        Scan(&a.ApartadoID, &a.LectorID, &a.LibroID, &a.FechaApartado, &a.FechaDevolucion, &a.EstadoA)

    if err != nil {
        if err == pgx.ErrNoRows { // Si usas pgx
            return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
                "statusCode": fiber.StatusNotFound,
                "intCode":    "E01",
                "data":       []fiber.Map{{"error": "Apartado no encontrado"}},
            })
        }
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "statusCode": fiber.StatusInternalServerError,
            "intCode":    "E03",
            "data":       []fiber.Map{{"error": err.Error()}},
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "statusCode": fiber.StatusOK,
        "intCode":    "S01",
        "data": fiber.Map{"apartado": a},
    })
}



// POST /sections
func AddApartado(c *fiber.Ctx) error {
	var aInput models.SectionInput

	if err := c.BodyParser(&aInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": 400,
			"intCode":    "W01",
			"data":       []fiber.Map{{"error": "Datos inválidos"}},
		})
	}

	if aInput.LectorID == 0 || aInput.LibroID == 0 || aInput.EstadoA == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": 400,
			"intCode":    "W02",
			"data":       []fiber.Map{{"error": "lector_id, libro_id y estado_a son obligatorios"}},
		})
	}

	// Parsear fecha_devolucion si se envía
	var fechaDevolucion *time.Time
	if aInput.FechaDevolucion != "" {
		fd, err := time.Parse("02/01/2006", aInput.FechaDevolucion)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"statusCode": 400,
				"intCode":    "W03",
				"data":       []fiber.Map{{"error": "Formato de fecha_devolucion inválido. Usa DD/MM/AAAA"}},
			})
		}
		fechaDevolucion = &fd
	}

	query := `
		INSERT INTO apartados (lector_id, libro_id, fecha_devolucion, estado_a)
		VALUES ($1, $2, $3, $4)
		RETURNING apartado_id
	`
	var newID int
	err := config.Conn.QueryRow(context.Background(), query, aInput.LectorID, aInput.LibroID, fechaDevolucion, aInput.EstadoA).Scan(&newID)
	if err != nil {
		log.Println("Error al insertar apartado:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": 500,
			"intCode":    "E01",
			"data":       []fiber.Map{{"error": "Error interno al insertar apartado"}},
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"statusCode": 201,
		"intCode":    "S01",
		"data":       []fiber.Map{{"message": "Apartado registrado correctamente", "apartado_id": newID}},
	})
}

// PUT /sections/:id
func UpdateApartado(c *fiber.Ctx) error {
	id := c.Params("id")
	var aInput models.SectionInput

	if err := c.BodyParser(&aInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": 400,
			"intCode":    "W01",
			"data":       []fiber.Map{{"error": "Datos inválidos"}},
		})
	}

	query := "UPDATE apartados SET "
	args := []interface{}{}
	argIndex := 1

	if aInput.LectorID != 0 {
		query += fmt.Sprintf("lector_id=$%d, ", argIndex)
		args = append(args, aInput.LectorID)
		argIndex++
	}
	if aInput.LibroID != 0 {
		query += fmt.Sprintf("libro_id=$%d, ", argIndex)
		args = append(args, aInput.LibroID)
		argIndex++
	}
	if aInput.EstadoA != "" {
		query += fmt.Sprintf("estado_a=$%d, ", argIndex)
		args = append(args, aInput.EstadoA)
		argIndex++
	}
	if aInput.FechaDevolucion != "" {
		fd, err := time.Parse("01/01/2000", aInput.FechaDevolucion)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"statusCode": 400,
				"intCode":    "W02",
				"data":       []fiber.Map{{"error": "Formato de fecha_devolucion inválido. Usa DD/MM/AAAA"}},
			})
		}
		query += fmt.Sprintf("fecha_devolucion=$%d, ", argIndex)
		args = append(args, fd)
		argIndex++
	}

	if len(args) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": 400,
			"intCode":    "W03",
			"data":       []fiber.Map{{"error": "No se enviaron campos para actualizar"}},
		})
	}

	// Quitar la última coma y espacio
	query = query[:len(query)-2]
	query += fmt.Sprintf(" WHERE apartado_id=$%d", argIndex)
	args = append(args, id)

	_, err := config.Conn.Exec(context.Background(), query, args...)
	if err != nil {
		log.Println("Error al actualizar apartado:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": 500,
			"intCode":    "E01",
			"data":       []fiber.Map{{"error": "No se pudo actualizar el apartado"}},
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": 200,
		"intCode":    "S01",
		"data":       []fiber.Map{{"mensaje": "Apartado actualizado correctamente"}},
	})
}

// DELETE /sections/:id
func DeleteApartado(c *fiber.Ctx) error {
	id := c.Params("id")

	_, err := config.Conn.Exec(context.Background(), "UPDATE apartados SET estado_a = 'inactivo' WHERE apartado_id = $1", id)
	if err != nil {
		log.Println("Error al eliminar apartado:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": 500,
			"intCode":    "E01",
			"data":       []fiber.Map{{"error": "No se pudo eliminar el apartado"}},
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": 200,
		"intCode":    "S01",
		"data":       []fiber.Map{{"mensaje": "Apartado eliminado correctamente"}},
	})
}

func CancelApartado(c *fiber.Ctx) error {
    apartadoID := c.Params("apartado_id") // o identifica con libro_id y lector_id

    if apartadoID == "" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "statusCode": fiber.StatusBadRequest,
            "intCode":    "E02",
            "data":       []fiber.Map{{"error": "apartado_id es requerido"}},
        })
    }

    // Actualizar el estado a 'cancelado'
    cmdTag, err := config.Conn.Exec(context.Background(), `
        UPDATE apartados 
        SET estado_a = 'cancelado', fecha_devolucion = NOW() 
        WHERE apartado_id = $1 AND estado_a = 'apartado'`,
        apartadoID,
    )
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "statusCode": fiber.StatusInternalServerError,
            "intCode":    "E03",
            "data":       []fiber.Map{{"error": err.Error()}},
        })
    }

    if cmdTag.RowsAffected() == 0 {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "statusCode": fiber.StatusNotFound,
            "intCode":    "E04",
            "data":       []fiber.Map{{"error": "No se encontró apartado activo con ese id"}},
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "statusCode": fiber.StatusOK,
        "intCode":    "S01",
        "data":       fiber.Map{"message": "Apartado cancelado correctamente"},
    })
}

