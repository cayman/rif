package service

import (
	"errors"
	"rif/internal/consts/errs"
	"rif/internal/models"

	"gorm.io/gorm"
)

type AuthService struct {
	DB *gorm.DB
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{DB: db}
}

func (s *AuthService) Authenticate(username, password string) (*models.User, error) {
	var user models.User
	err := s.DB.Where("login = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New(errs.InvalidCredentials)
		}
		return nil, err
	}

	if user.Password != password {
		return nil, errors.New(errs.InvalidCredentials)
	}

	return &user, nil
}

func (s *AuthService) GetUser(id int64) (*models.User, error) {
	if id <= 0 {
		return nil, errors.New(errs.InvalidUserID)
	}
	var user models.User
	err := s.DB.First(&user, id).Error
	return &user, err
}
