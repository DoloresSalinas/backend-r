package handlers

import (
	"context"
	"time"
	"backend/config"
	"backend/models"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
)

// GET /books
func GetBooks(c *fiber.Ctx) error {
	rows, err := config.Conn.Query(context.Background(), `
		SELECT libro_id, titulo, genero, fecha_publicacion, sinopsis, estado_l, autor_id, imagen_url
		FROM libros where estado_l != 'inactivo'`)
	if err != nil {
		return errorResponse(c, err)
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		err := rows.Scan(&b.LibroID, &b.Titulo, &b.Genero, &b.FechaPublicacion, &b.Sinopsis, &b.EstadoL, &b.AutorID, &b.ImagenUrl)
		if err != nil {
			return errorResponse(c, err)
		}
		books = append(books, b)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": "200",
		"intCode":    "S01",
		"data": fiber.Map{
			"books": books,
		},
	})
}


// GET /books/:id
func GetBook(c *fiber.Ctx) error {
	id := c.Params("id")
	var b models.Book

	err := config.Conn.QueryRow(context.Background(), `
		SELECT libro_id, titulo, genero, fecha_publicacion, sinopsis, estado_l, autor_id, imagen_url
		FROM libros WHERE libro_id = $1`, id).
		Scan(&b.LibroID, &b.Titulo, &b.Genero, &b.FechaPublicacion, &b.Sinopsis, &b.EstadoL, &b.AutorID, &b.ImagenUrl)

	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"statusCode": fiber.StatusNotFound,
			"intCode":    "E01",
			"data": []fiber.Map{{"error": "Libro no encontrado"}},
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": "200",
		"intCode":    "S01",
		"data": fiber.Map{"book": b},
	})
}

func GetBooksAutor(c *fiber.Ctx) error {
	id := c.Params("id")
	rows, err := config.Conn.Query(context.Background(), `
		SELECT libro_id, titulo, genero, fecha_publicacion, sinopsis, estado_l, autor_id, imagen_url
		FROM libros WHERE autor_id = $1`, id)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": fiber.StatusInternalServerError,
			"intCode":    "E02",
			"data":       []fiber.Map{{"error": "Error al consultar libros"}},
		})
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		err := rows.Scan(&b.LibroID, &b.Titulo, &b.Genero, &b.FechaPublicacion, &b.Sinopsis, &b.EstadoL, &b.AutorID, &b.ImagenUrl)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"statusCode": fiber.StatusInternalServerError,
				"intCode":    "E03",
				"data":       []fiber.Map{{"error": "Error al leer datos del libro"}},
			})
		}
		books = append(books, b)
	}

	if len(books) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"statusCode": fiber.StatusNotFound,
			"intCode":    "E04",
			"data":       []fiber.Map{{"error": "No se encontraron libros para este autor"}},
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": "200",
		"intCode":    "S01",
		"data":       books,
	})
}


// POST /books
// POST /books
func AddBook(c *fiber.Ctx) error {
	var b models.BookInput

	if err := c.BodyParser(&b); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": 400,
			"intCode":    "W01",
			"data":       []fiber.Map{{"error": "Datos inválidos"}},
		})
	}

	// Convertir fecha_publicacion (string) a time.Time
	layout := "02/01/2006" // Formato esperado: DD/MM/AAAA
	fechaPublicacion, err := time.Parse(layout, b.FechaPublicacion)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": 400,
			"intCode":    "W02",
			"data":       []fiber.Map{{"error": "Formato de fecha inválido. Usa DD/MM/AAAA"}},
		})
	}

	// Ejecutar la inserción en la base de datos
	_, err = config.Conn.Exec(context.Background(), `
		INSERT INTO libros (titulo, genero, fecha_publicacion, sinopsis, estado_l, autor_id, imagen_url) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`,
		b.Titulo, b.Genero, fechaPublicacion, b.Sinopsis, b.EstadoL, b.AutorID, b.ImagenUrl,
	)
	if err != nil {
		log.Println("Error al insertar libro:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": 500,
			"intCode":    "E01",
			"data":       []fiber.Map{{"error": "Error interno al insertar el libro"}},
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"statusCode": 201,
		"intCode":    "S01",
		"data":       []fiber.Map{{"message": "Libro insertado correctamente"}},
	})
}

func UpdateBook(c *fiber.Ctx) error {
	id := c.Params("id")
	var libroInput models.BookInput

	if err := c.BodyParser(&libroInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": 400,
			"intCode":    "W01",
			"data":       []fiber.Map{{"error": "Datos inválidos"}},
		})
	}

	query := "UPDATE libros SET "
	args := []interface{}{}
	argIndex := 1

	if libroInput.Titulo != "" {
		query += fmt.Sprintf("titulo=$%d, ", argIndex)
		args = append(args, libroInput.Titulo)
		argIndex++
	}
	if libroInput.Genero != "" {
		query += fmt.Sprintf("genero=$%d, ", argIndex)
		args = append(args, libroInput.Genero)
		argIndex++
	}
	if libroInput.FechaPublicacion != "" {
		nac, err := time.Parse("02/01/2006", libroInput.FechaPublicacion)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"statusCode": 400,
				"intCode":    "W02",
				"data":       []fiber.Map{{"error": "Formato de fecha inválido, usa dd/mm/yyyy"}},
			})
		}
		query += fmt.Sprintf("fecha_publicacion=$%d, ", argIndex)
		args = append(args, nac)
		argIndex++
	}
	if libroInput.Sinopsis != "" {
		query += fmt.Sprintf("sinopsis=$%d, ", argIndex)
		args = append(args, libroInput.Sinopsis)
		argIndex++
	}
	if libroInput.EstadoL != "" {
		query += fmt.Sprintf("estado_l=$%d, ", argIndex)
		args = append(args, libroInput.EstadoL)
		argIndex++
	}
	if libroInput.AutorID != 0 {
		query += fmt.Sprintf("autor_id=$%d, ", argIndex)
		args = append(args, libroInput.AutorID)
		argIndex++
	}
	if libroInput.ImagenUrl != nil && *libroInput.ImagenUrl != "" {
		query += fmt.Sprintf("imagen_url=$%d, ", argIndex)
		args = append(args, libroInput.ImagenUrl)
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

	query += fmt.Sprintf(" WHERE libro_id=$%d", argIndex)
	args = append(args, id)

	_, err := config.Conn.Exec(context.Background(), query, args...)
	if err != nil {
		log.Println("Error al actualizar libro:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": 500,
			"intCode":    "E01",
			"data":       []fiber.Map{{"error": "No se pudo actualizar el libro"}},
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": 200,
		"intCode":    "S01",
		"data":       []fiber.Map{{"mensaje": "Libro actualizado correctamente"}},
	})
}




func DeleteBook(c *fiber.Ctx) error {
	id := c.Params("id")

	_, err := config.Conn.Exec(context.Background(),"UPDATE libros  SET estado_l = 'inactivo' WHERE libro_id = $1", id)
	if err != nil {
		log.Println("Error al eliminar libro:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "No se pudo eliminar el libro",
		})
	} 

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"statusCode": 201,
		"intCode":    "S01",
		"data":       []fiber.Map{{"message": "Libro eliminado correctamente"}},
	})	
}
