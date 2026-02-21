package handler

import (
	"go_fiber_api/model"
	"go_fiber_api/service"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService}
}

func (h *AuthHandler) Register(ctx *fiber.Ctx) error {
	var req model.CreateUserInput

	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	err := h.authService.Register(ctx, req)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "User created successfully"})
}

func (h *AuthHandler) Login(ctx *fiber.Ctx) error {
	var req model.LoginInput

	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	token, err := h.authService.Login(ctx, req)
	if err != nil {
		return ctx.Status(401).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{
		"access_token": token,
		"token_type":   "Bearer",
	})
}

func (h *AuthHandler) Profile(ctx *fiber.Ctx) error {
	user, err := h.authService.Profile(ctx)
	if err != nil {
		return ctx.Status(401).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(user)
}
