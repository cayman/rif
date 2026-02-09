package service

import (
	"errors"
	"rif/internal/consts/errs"
	"rif/internal/models"
	"time"

	"github.com/gorilla/securecookie"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	DB *gorm.DB
	sc *securecookie.SecureCookie
}

func NewAuthService(db *gorm.DB, hashKey []byte) *AuthService {
	return &AuthService{
		DB: db,
		sc: securecookie.New(hashKey, nil),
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

	// 1. Try to compare as bcrypt hash
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err == nil {
		// Password match
		return &user, nil
	}

	// 2. If bcrypt failed, check if it is a legacy plain text password
	if user.Password == password {
		// Match found! Upgrade to bcrypt immediately
		hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err // Should not happen
		}

		user.Password = string(hashed)
		if err := s.DB.Save(&user).Error; err != nil {
			// If save fails, we still allow login, but migration failed
			// Log error here if logger available
		}

		return &user, nil
	}

	return nil, errors.New(errs.InvalidCredentials)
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

// GenerateFormId creates a signed token with current timestamp
func (s *AuthService) GenerateFormId() (string, error) {
	return s.sc.Encode("form_ts", time.Now().Unix())
}

// ValidateFormId checks if the token is valid and returns the duration since generation
func (s *AuthService) ValidateFormId(token string) (time.Duration, error) {
	var ts int64
	if err := s.sc.Decode("form_ts", token, &ts); err != nil {
		return 0, err
	}

	generatedAt := time.Unix(ts, 0)
	return time.Since(generatedAt), nil
}
