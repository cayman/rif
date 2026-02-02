package service

import (
	"errors"
	"rif/internal/consts/errs"
	"rif/internal/models"

	"github.com/gorilla/securecookie"
	"gorm.io/gorm"
)

type AuthService struct {
	DB *gorm.DB
	sc *securecookie.SecureCookie
}

func NewAuthService(db *gorm.DB, hashKey []byte) *AuthService {
	return &AuthService{
		DB: db,
		sc: securecookie.New(hashKey, nil), // Block key is nil (no encryption, just signing)
	}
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

	// TODO: Use bcrypt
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

// CreateSession creates a signed session cookie value
func (s *AuthService) CreateSession(userID int64) (string, error) {
	encoded, err := s.sc.Encode("session", userID)
	if err != nil {
		return "", err
	}
	return encoded, nil
}

// ValidateSession decodes and validates the session cookie
func (s *AuthService) ValidateSession(cookieValue string) (int64, error) {
	var userID int64
	if err := s.sc.Decode("session", cookieValue, &userID); err != nil {
		return 0, err
	}
	return userID, nil
}
