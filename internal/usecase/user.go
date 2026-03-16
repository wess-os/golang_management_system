package usecase

import (
	"context"
	"errors"

	"github.com/wess-os/golang_management_system/internal/repository"
	"golang.org/x/crypto/bcrypt"

	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type UserUseCase struct {
	repo repository.Store
}
type LoginParams struct {
	Email    string
	Password string
}

func NewUserUseCase(repo repository.Store) *UserUseCase {
	return &UserUseCase{
		repo: repo,
	}
}

type CreateUserParams struct {
	Name     string
	Email    string
	Password string
	Role     string
}

// Logic to create a new user
func (uc *UserUseCase) Create(ctx context.Context, arg CreateUserParams) (repository.CreateUserRow, error) {
	if arg.Email == "" || arg.Password == "" {
		return repository.CreateUserRow{}, errors.New("email and password are required")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(arg.Password), bcrypt.DefaultCost)
	if err != nil {
		return repository.CreateUserRow{}, err
	}

	user, err := uc.repo.CreateUser(ctx, repository.CreateUserParams{
		Name:         arg.Name,
		Email:        arg.Email,
		PasswordHash: string(hashedPassword),
		Role:         arg.Role,
	})

	if err != nil {
		return repository.CreateUserRow{}, err
	}

	return user, nil
}

// Loic to login
func (uc *UserUseCase) Login(ctx context.Context, arg LoginParams) (string, error) {
	user, err := uc.repo.GetUserByEmail(ctx, arg.Email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(arg.Password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  user.ID,
		"role": user.Role,
		"exp":  time.Now().Add(time.Hour * 24).Unix(),
	})

	secret := os.Getenv("JWT_SECRET")
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
