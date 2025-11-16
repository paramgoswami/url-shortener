package controller

import (
	"log"
	"regexp"
	"time"
	"url-shortener/backend/internal/config"
	"url-shortener/backend/internal/constants"
	"url-shortener/backend/internal/entity"
	"url-shortener/backend/internal/repository/postgres"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const emailRegex = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,6}$`

var compiledEmailRegex = regexp.MustCompile(emailRegex)

func RegisterUser(email string, password string) error {
	err := validateUser(email, password)
	if err != nil {
		return err
	}
	exists, err := checkIfUserExists(email)
	if err != nil {
		log.Printf("error checking if user exists: %v", err)
		return err
	}
	if exists {
		return constants.ErrUserAlreadyExists
	}
	hashedPassword, err := hashPassword(password)
	if err != nil {
		log.Printf("error hashing password: %v", err)
		return err
	}
	user := &entity.User{
		Email:        email,
		PasswordHash: hashedPassword,
	}
	return postgres.CreateUser(user)
}

func LoginUser(email string, password string) (string, error) {
	err := validateUser(email, password)
	if err != nil {
		return "", err
	}
	user, err := postgres.GetUserByEmail(email)
	if err != nil {
		log.Printf("error getting user by email: %v", err)
		return "", constants.ErrInvalidCredentials
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", constants.ErrPasswordIncorrect
	}
	token, err := generateJWTToken(user.ID)
	if err != nil {
		return "", err
	}
	return token, nil
}

func validateUser(email string, password string) error {
	if email == "" {
		return constants.ErrEmailRequired
	}
	if password == "" {
		return constants.ErrPasswordRequired
	}
	if !IsValidEmailRegex(email) {
		return constants.ErrInvalidEmailFormat
	}
	if len(password) < 8 {
		return constants.ErrPasswordTooShort
	}
	return nil
}

// IsValidEmailRegex uses a regex to check the format.
func IsValidEmailRegex(email string) bool {
	return compiledEmailRegex.MatchString(email)
}

func checkIfUserExists(email string) (bool, error) {
	return postgres.EmailExists(email)
}

func hashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func generateJWTToken(userID int32) (string, error) {
	expirationHours := time.Duration(config.ApplicationConfig.JWT.ExpirationHours) * time.Hour
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(expirationHours).Unix(),
	})
	return token.SignedString([]byte(config.ApplicationConfig.JWT.Secret))
}
