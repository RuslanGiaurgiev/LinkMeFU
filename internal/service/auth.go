package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"linkmefu/internal/model"
	"linkmefu/internal/repository"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	userRepo     repository.UserRepository
	jwtSecret    string
	emailService *EmailService
}

func NewAuthService(userRepo repository.UserRepository, jwtSecret string, emailService *EmailService) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		jwtSecret:    jwtSecret,
		emailService: emailService,
	}
}

func (s *AuthService) RequestMagicLink(email string) error {
	// Проверяем, что email из edu.fa.ru
	if !s.isValidEduEmail(email) {
		return errors.New("only @edu.fa.ru emails are allowed")
	}

	// Генерируем токен
	token, err := generateToken()
	if err != nil {
		return err
	}

	// Создаем запись в БД
	magicLink := &model.MagicLink{
		Email:     email,
		Token:     token,
		ExpiresAt: time.Now().Add(24 * time.Hour), // Токен действует 24 часа
	}

	if err := s.userRepo.CreateMagicLink(magicLink); err != nil {
		return err
	}

	// Отправляем email
	return s.emailService.SendMagicLink(email, token)
}

func (s *AuthService) ValidateMagicLink(token string) (string, error) {
	// Получаем magic link из БД
	magicLink, err := s.userRepo.GetMagicLink(token)
	if err != nil {
		return "", err
	}

	if magicLink == nil {
		return "", errors.New("invalid token")
	}

	if magicLink.Used {
		return "", errors.New("token already used")
	}

	if time.Now().After(magicLink.ExpiresAt) {
		return "", errors.New("token expired")
	}

	// Помечаем токен как использованный
	if err := s.userRepo.MarkMagicLinkUsed(token); err != nil {
		return "", err
	}

	// Создаем или получаем пользователя
	user, err := s.userRepo.GetUserByEmail(magicLink.Email)
	if err != nil {
		return "", err
	}

	if user == nil {
		// Создаем нового пользователя
		user = &model.User{
			Email:    magicLink.Email,
			Username: generateUsernameFromEmail(magicLink.Email),
		}
		if err := s.userRepo.CreateUser(user); err != nil {
			return "", err
		}
	}

	// Генерируем JWT токен
	jwtToken, err := s.generateJWT(user.ID)
	if err != nil {
		return "", err
	}

	return jwtToken, nil
}

func (s *AuthService) generateJWT(userID int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(), // 7 дней
	})

	return token.SignedString([]byte(s.jwtSecret))
}

func (s *AuthService) ValidateJWT(tokenString string) (float64, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return 0, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID := claims["user_id"].(float64)
		return userID, nil
	}

	return 0, errors.New("invalid token")
}

func (s *AuthService) isValidEduEmail(email string) bool {
	// ПРОСТАЯ И НАДЕЖНАЯ ПРОВЕРКА
	return strings.HasSuffix(email, "@edu.fa.ru")
}

func generateToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func generateUsernameFromEmail(email string) string {
	// Берем часть email до @
	if atIndex := strings.Index(email, "@"); atIndex != -1 {
		return email[:atIndex]
	}
	return "user"
}
