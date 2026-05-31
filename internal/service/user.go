package service

import (
	"context"
	"ecommerce-app/configs"
	"ecommerce-app/internal/dto"
	"ecommerce-app/internal/model"
	"ecommerce-app/internal/repository"
	"ecommerce-app/internal/util"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Register(context context.Context, req *dto.RegisterRequest, role string) error
	Login(context context.Context, req *dto.LoginRequest) (string, error)
}

type userService struct {
	repo   repository.UserRepository
	config *configs.Config
}

func NewUserService(repo repository.UserRepository, cfg *configs.Config) UserService {
	return &userService{repo: repo, config: cfg}
}

func (s *userService) Register(context context.Context, req *dto.RegisterRequest, role string) error {
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &model.User{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     req.Phone,
		Password:  string(hashedPass),
		Role:      role,
	}

	return s.repo.CreateUser(context, user)
}

func (s *userService) Login(context context.Context, req *dto.LoginRequest) (string, error) {
	user, err := s.repo.GetUserByEmail(context, req.Email)
	if err != nil {
		return "", errors.New("Invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", errors.New("Invalid email or password")
	}

	return util.GenerateToken(user.Email, user.ID, user.Role, s.config.SecretKey)
}
