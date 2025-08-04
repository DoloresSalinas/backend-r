package handlers

import (
	"context"
	"time"
	"unicode"
	"log"
	"strings" 

	"backend/config"
	"backend/models"
	"backend/utils"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"github.com/pquerna/otp/totp"  
	"github.com/jackc/pgx/v5"
)

func esPasswordSegura(password string) bool {
	if len(password) < 12 {
		return false
	}

	var tieneLetra, tieneNumero, tieneSimbolo bool
	for _, c := range password {
		switch {
		case unicode.IsLetter(c):
			tieneLetra = true
		case unicode.IsDigit(c):
			tieneNumero = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			tieneSimbolo = true
		}
	}
	return tieneLetra && tieneNumero && tieneSimbolo
}

func VerifyOTP(c *fiber.Ctx) error {
	var body struct {
		Email string `json:"email"`
		TokenOTP string `json:"tokenOTP"`
	} 
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": fiber.StatusBadRequest,
			"intCode":    "E01",
			"data": []fiber.Map{
				{
					"error": "Datos inválidos",
				},
			},
		})
	}

	var secret string
	err := config.Conn.QueryRow(context.Background(), `
		SELECT mfa_secret FROM Usuarios WHERE email=$1`, body.Email).Scan(&secret)

		
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": fiber.StatusBadRequest,
			"intCode":    "E01",
			"data": []fiber.Map{
				{
					"error": "Usuario no encontrado",
				},
			},
		})
	}

	valid := totp.Validate(body.TokenOTP, secret)
	if !valid { 
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": fiber.StatusBadRequest,
			"intCode":    "E01",
			"data": []fiber.Map{
				{
					"error": "Código inválido",
				},
			},
		})
	} 

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": 200,
		"intCode":    "S01",
		"data": []fiber.Map{
			{
				"success": true,
			},
		},
	})
}


func Register(c *fiber.Ctx) error {
	var u models.UserInput

	if err := c.BodyParser(&u); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": fiber.StatusBadRequest,
			"intCode":    "E01",
			"data": []fiber.Map{{"error": "Error al parsear entrada"}},
		})
	}

	var existe bool
	err := config.Conn.QueryRow(context.Background(),
		"SELECT EXISTS(SELECT 1 FROM roles WHERE rol_id = $1)", u.RolID).Scan(&existe)
	if err != nil {
		log.Println("Error validando rol:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": fiber.StatusInternalServerError,
			"intCode":    "E01",
			"data":       []fiber.Map{{"error": "Error interno del servidor"}},
		})
	}
	if !existe {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": fiber.StatusBadRequest,
			"intCode":    "E01",
			"data":       []fiber.Map{{"error": "Rol no reconocido"}},
		})
	}

	

	var fechaNacimiento time.Time
	if u.FechaNacimiento != "" {
		var err error
		fechaNacimiento, err = time.Parse("02/01/2006", u.FechaNacimiento)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"statusCode": fiber.StatusBadRequest,
				"intCode":    "E01",
				"data": []fiber.Map{{"error": "Fecha inválida, formato dd/mm/yyyy"}},
			})
		}
	}

	if !esPasswordSegura(u.Password) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": fiber.StatusBadRequest,
			"intCode":    "E02",
			"data": []fiber.Map{{"error": "La contraseña debe tener al menos 12 caracteres, incluir letras, números y símbolos."}},
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": fiber.StatusInternalServerError,
			"intCode":    "E01",
			"data": []fiber.Map{{"error": "Error al encriptar contraseña"}},
		})
	}

	// Generar clave TOTP para MFA
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "BibliotecaApp",
		AccountName: u.Email,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": fiber.StatusInternalServerError,
			"intCode":    "E01",
			"data": []fiber.Map{{"error": "Error generando clave MFA"}},
		})
	}

	var usuarioID int
	var fechaRegistro time.Time

	err = config.Conn.QueryRow(context.Background(), `
		INSERT INTO usuarios (
			nombre, app, apm, email, password, telefono, direccion,
			fecha_nacimiento, nacionalidad, rol_id, estado_us, fecha_registro, mfa_secret
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,DEFAULT,$12)
		RETURNING usuario_id, fecha_registro
	`,
		u.Nombre, u.App, u.Apm, u.Email, string(hashedPassword),
		u.Telefono, u.Direccion, fechaNacimiento,
		u.Nacionalidad, u.RolID, u.EstadoUs, key.Secret(),
	).Scan(&usuarioID, &fechaRegistro)

	if err != nil {
		log.Println("Error al registrar usuario:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": fiber.StatusInternalServerError,
			"intCode":    "E01",
			"data": []fiber.Map{{"error": "Error interno del servidor"}},
		})
	}

	otpUrl := key.URL()

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"statusCode": 200,
		"intCode":    "S01",
		"data": []fiber.Map{{
			"usuario_id":     usuarioID,
			"fecha_registro": fechaRegistro,
			"mfaSecret":      key.Secret(),
			"otpUrl":         otpUrl,
			"mensaje":        "Usuario creado correctamente",
		}},
	})
}


func Login(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"statusCode": fiber.StatusBadRequest,
			"intCode":    "E01",
			"data":       []fiber.Map{{"error": "Error al parsear datos"}},
		})
	}

	req.Email = strings.TrimSpace(req.Email)
	req.Password = strings.TrimSpace(req.Password)

	var id int
	var nombre string
	var hashedPassword string 

	err := config.Conn.QueryRow(context.Background(), `
		SELECT usuario_id, nombre, password FROM usuarios WHERE email=$1`, req.Email).Scan(&id, &nombre, &hashedPassword )

	if err == pgx.ErrNoRows {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"statusCode": fiber.StatusUnauthorized,
			"intCode":    "E01",
			"data":       []fiber.Map{{"error": "Email incorrecto"}},
		})
	} else if err != nil {
		// Aquí deberías loggear el error para saber qué pasó
		log.Println("Error en consulta Login:", err)  
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": fiber.StatusInternalServerError,
			"intCode":    "E99",
			"data":       "Error interno",
		})
	}


	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Password))
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"statusCode": fiber.StatusUnauthorized,
			"intCode":    "E02",
			"data":       []fiber.Map{{"error": "Contraseña incorrecta"}},
		})
	}

	token, err := utils.CrearToken(id, nombre)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"statusCode": fiber.StatusInternalServerError,
			"intCode":    "F01",
			"data":       []fiber.Map{{"error": "No se pudo generar el token"}},
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"statusCode": 200,
		"intCode":    "S01",
		"data":       []fiber.Map{{"token": token}},
	})
}
