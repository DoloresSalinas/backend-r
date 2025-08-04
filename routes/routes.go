package routes

import (
	"backend/handlers"
	"backend/middleware"
	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3" //  Importa este paquete
)

func SetupUserRoutes(app *fiber.App) {
	api := app.Group("/usuarios")  

	api.Post("/register", handlers.Register)
	api.Post("/login", handlers.Login)
	api.Post("/verify-otp", handlers.VerifyOTP)

	// Grupo de rutas protegidas
	user := api.Group("/users") 

	//  Este middleware decodifica y valida el token
	user.Use(jwtware.New(jwtware.Config{
		SigningKey: []byte("clave_secreta"), //  debe coincidir con la usada en CrearToken
		ContextKey: "user",                  // Para usar c.Locals("user") en ExtractUserIDFromToken
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"statusCode": fiber.StatusUnauthorized,
				"intCode":    "E01",
				"data":       "Token inválido",
			})
		},
	}))

	// Tu middleware personalizado
	user.Use(middleware.AuthMiddleware())

	// Rutas con autorización
	user.Get("/", middleware.Authorize("GetUsers"), handlers.GetUsers) 
	user.Get("/:id", middleware.Authorize("GetUser"), handlers.GetUser)
	user.Put("/:id", middleware.Authorize("UpdateUser"), handlers.UpdateUser)
	user.Delete("/:id", middleware.Authorize("DeleteUser"), handlers.DeleteUser)
}

func SetupBookRoutes(app *fiber.App) {
	bookAPI := app.Group("/books")

	// Middleware JWT
	bookAPI.Use(jwtware.New(jwtware.Config{
		SigningKey: []byte("clave_secreta"),
		ContextKey: "user",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"statusCode": fiber.StatusUnauthorized,
				"intCode":    "E01",
				"data":       "Token inválido",
			})
		},
	}))

	// Middleware personalizado (opcional si tienes control por roles)
	bookAPI.Use(middleware.AuthMiddleware())

	// Rutas con autorización
	bookAPI.Post("/", middleware.Authorize("AddBook"), handlers.AddBook)
	bookAPI.Get("/:id", middleware.Authorize("GetBook"), handlers.GetBook)
	bookAPI.Get("/autor/:id", middleware.Authorize("GetBooksAutor"), handlers.GetBooksAutor)
	bookAPI.Get("/", middleware.Authorize("GetBooks"), handlers.GetBooks)
	bookAPI.Put("/:id", middleware.Authorize("UpdateBook"), handlers.UpdateBook)
	bookAPI.Delete("/:id", middleware.Authorize("DeleteBook"), handlers.DeleteBook)
} 

func SetupSectionRoutes(app *fiber.App) {
	sectionAPI := app.Group("/section")

	// Middleware JWT
	sectionAPI.Use(jwtware.New(jwtware.Config{
		SigningKey: []byte("clave_secreta"),
		ContextKey: "user",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"statusCode": fiber.StatusUnauthorized,
				"intCode":    "E01",
				"data":       "Token inválido",
			})
		},
	}))

	// Middleware personalizado (opcional si tienes control por roles)
	sectionAPI.Use(middleware.AuthMiddleware())

	// Rutas con autorización
	sectionAPI.Post("/", middleware.Authorize("AddApartado"), handlers.AddApartado)
	sectionAPI.Get("/:id", middleware.Authorize("GetApartado"), handlers.GetApartado)
	sectionAPI.Get("/:libro_id/:lector_id", middleware.Authorize("GetApartadoUser"), handlers.GetApartadoUser)
	sectionAPI.Get("/", middleware.Authorize("GetApartados"), handlers.GetApartados)
	sectionAPI.Put("/:id", middleware.Authorize("UpdateApartado"), handlers.UpdateApartado)
	sectionAPI.Delete("/:id", middleware.Authorize("DeleteApartado"), handlers.DeleteApartado)
	sectionAPI.Put("/cancelar/:apartado_id", middleware.Authorize("CancelApartado"), handlers.CancelApartado)

} 

