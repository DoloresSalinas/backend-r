package middleware

import ( 
	"backend/config"
	"backend/utils"
	"context" 
	"time"  
	"log"

	"github.com/gofiber/fiber/v2" 
)

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()

		// Extraer datos ANTES de usar la goroutine
		duration := time.Since(start)
		statusCode := c.Response().StatusCode()
		method := c.Method()
		url := c.OriginalURL()
		ip := c.IP()
		userAgent := c.Get("User-Agent")

		// Log a archivo (logrus)
		entry := utils.Log.WithFields(map[string]interface{}{
			"method":     method,
			"url":        url,
			"status":     statusCode,
			"ip":         ip,
			"userAgent":  userAgent,
			"durationMs": duration.Milliseconds(),
		})

		if statusCode >= 500 {
			entry.Error("Error en el request")
		} else {
			entry.Info("Request recibido")
		}

		// Guardar en PostgreSQL en segundo plano
		go func() {
			_, err := config.Conn.Exec(context.Background(), `
				INSERT INTO logs (method, url, status, ip, user_agent, response_time_ms)
				VALUES ($1, $2, $3, $4, $5, $6)
			`, method, url, statusCode, ip, userAgent, duration.Milliseconds())

			if err != nil {
				utils.Log.WithField("error", err.Error()).Error("❌ Error al guardar log en DB")
			}
		}()

		// Mostrar en consola
		log.Printf("📄 [%s] %s | Status: %d | IP: %s | UserAgent: %s | %dms\n",
			method, url, statusCode, ip, userAgent, duration.Milliseconds())

		return err
	}
}
