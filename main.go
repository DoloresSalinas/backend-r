package main

import (
	"backend/config"
	"backend/routes"
	"backend/utils"
	"backend/middleware" 

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/cors" // 👈 nuevo import

	"time"
)

func main() {
	utils.InitLogger()
	config.InitDB()
	defer config.Conn.Close()

	app := fiber.New()

	// 👇 Middleware CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:4200",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	app.Use(middleware.Logger())

	app.Use(limiter.New(limiter.Config{
		Max:        50,
		Expiration: 30 * time.Second,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"statusCode": fiber.StatusTooManyRequests,
				"intCode":    "E-LIMIT",
				"data": []fiber.Map{
					{"error": "Demasiadas solicitudes. Intenta más tarde"},
				},
			})
		},
	}))

	routes.SetupUserRoutes(app)
	routes.SetupBookRoutes(app)
	routes.SetupSectionRoutes(app) 

	app.Listen(":3000")
}
