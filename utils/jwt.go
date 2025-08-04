package utils

import (
    "time"
    "github.com/golang-jwt/jwt/v5"
    "fmt"
	"github.com/gofiber/fiber/v2"
    "errors"
    
)

var claveSecreta = []byte("clave_secreta")

func CrearToken(id int, nombre string) (string, error) {
    claims := jwt.MapClaims{
        "user_id": id,  
        "nombre":   nombre, 
        "exp": time.Now().Add(60 * time.Minute).Unix(), 
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(claveSecreta)
}

func ValidarToken(tokenString string) (*jwt.Token, error) {
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("método de firma inesperado: %v", token.Header["alg"])
        }
        return claveSecreta, nil
    })

    if err != nil {
        return nil, err
    }

    return token, nil
}

func ExtractUserIDFromToken(c *fiber.Ctx) (int, error) {
	localUser := c.Locals("user")
	if localUser == nil {
		return 0, errors.New("no hay token en el contexto")
	}

	token, ok := localUser.(*jwt.Token)
	if !ok || token == nil {
		return 0, errors.New("token inválido")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("claims inválidos")
	}

	idFloat, ok := claims["user_id"].(float64)
	if !ok {
		return 0, errors.New("claim user_id no encontrado")
	}

	return int(idFloat), nil
}