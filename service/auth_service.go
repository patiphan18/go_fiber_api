package service

import (
	"errors"
	"fmt"
	"go_fiber_api/config"
	middleware "go_fiber_api/midleware"

	errset "go_fiber_api/errset"
	"go_fiber_api/model"
	repo "go_fiber_api/repo"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx *fiber.Ctx, input model.CreateUserInput) error
	Login(ctx *fiber.Ctx, input model.LoginInput) (string, error)
	Profile(ctx *fiber.Ctx) (*model.User, error)
}

type authService struct {
	userRepo repo.UserRepository
}

func NewAuthService(userRepo repo.UserRepository) AuthService {
	return &authService{userRepo}
}

func (s *authService) Register(ctx *fiber.Ctx, input model.CreateUserInput) error {
	if input.Password != input.ConfirmPassword {
		return errors.New("password and confirm password not match")
	}

	existing, _ := s.userRepo.FindByUsername(ctx.Context(), input.Username)
	if existing != nil {
		return errors.New("username already exists")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	if err != nil {
		return err
	}

	user := &model.User{
		ID:       model.GenerateNewID(),
		Username: input.Username,
		Password: string(hashed),
	}

	return s.userRepo.Create(ctx.Context(), user)
}

func (s *authService) Login(ctx *fiber.Ctx, input model.LoginInput) (string, error) {
	user, err := s.userRepo.FindByUsername(ctx.Context(), input.Username)
	if err != nil && err != mongo.ErrNoDocuments {
		return "", fmt.Errorf("fail to find by username: %w", err)
	}

	if user == nil {
		return "", errors.New("username incorrect")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		return "", errors.New("password incorrect")
	}

	claims := jwt.MapClaims{
		"id":       user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(config.JwtExpire()).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(config.JwtSecret)
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func (s *authService) Profile(ctx *fiber.Ctx) (*model.User, error) {
	user, err := middleware.GetUser(ctx)
	if err != nil {
		return nil, errset.ErrUnAuthentication
	}

	result, err := s.userRepo.FindByUserID(ctx.Context(), user.ID)
	if err != nil && err != mongo.ErrNoDocuments {
		return nil, fmt.Errorf("fail to find by userID: %w", err)
	}

	if result == nil {
		return nil, errors.New("user not found")
	}

	return result, nil
}
