package middleware

import (
	"errors"
	"go_fiber_api/model"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

func GetUser(c *fiber.Ctx) (*model.UserJWT, error) {
	token, ok := c.Locals("user").(*jwt.Token)
	if !ok {
		return nil, errors.New("invalid jwt token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid jwt claims")
	}

	userID, ok := claims["id"].(string)
	if !ok {
		return nil, errors.New("id not found in token")
	}

	username, ok := claims["username"].(string)
	if !ok {
		return nil, errors.New("username not found in token")
	}

	return &model.UserJWT{
		ID:       userID,
		Username: username,
	}, nil
}
