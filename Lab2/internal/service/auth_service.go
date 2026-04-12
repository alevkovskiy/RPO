package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"lab2/internal/models"
	"lab2/internal/repository"
)

// AuthClaims описывает полезную нагрузку JWT-токена.
type AuthClaims struct {
	UserID int64  `json:"user_id"`
	Login  string `json:"login"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
}

// AuthService отвечает за вход по логину/паролю и выпуск JWT.
type AuthService struct {
	users     *repository.UserRepository
	jwtSecret []byte
}

func NewAuthService(users *repository.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		users:     users,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *AuthService) Login(login, password string) (string, *models.User, error) {
	user, err := s.users.GetByLogin(login)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, ErrUnauthorized
	}

	if HashPassword(password) != user.PasswordHash {
		return "", nil, ErrUnauthorized
	}

	token, err := s.GenerateToken(user)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *AuthService) GenerateToken(user *models.User) (string, error) {
	headerJSON, err := json.Marshal(map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	})
	if err != nil {
		return "", fmt.Errorf("не удалось сериализовать jwt header: %w", err)
	}

	claimsJSON, err := json.Marshal(AuthClaims{
		UserID: user.ID,
		Login:  user.Login,
		Role:   user.Role,
		Exp:    time.Now().Add(24 * time.Hour).Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("не удалось сериализовать jwt payload: %w", err)
	}

	headerPart := base64.RawURLEncoding.EncodeToString(headerJSON)
	payloadPart := base64.RawURLEncoding.EncodeToString(claimsJSON)
	signingInput := headerPart + "." + payloadPart

	mac := hmac.New(sha256.New, s.jwtSecret)
	_, _ = mac.Write([]byte(signingInput))
	signaturePart := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return signingInput + "." + signaturePart, nil
}

func (s *AuthService) ParseToken(token string) (*AuthClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrUnauthorized
	}

	signingInput := parts[0] + "." + parts[1]

	mac := hmac.New(sha256.New, s.jwtSecret)
	_, _ = mac.Write([]byte(signingInput))
	expectedSignature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expectedSignature), []byte(parts[2])) {
		return nil, ErrUnauthorized
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrUnauthorized
	}

	var claims AuthClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, ErrUnauthorized
	}

	if claims.Exp < time.Now().Unix() {
		return nil, ErrUnauthorized
	}

	return &claims, nil
}

// HashPassword хеширует пароль с помощью SHA-256.
func HashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}
