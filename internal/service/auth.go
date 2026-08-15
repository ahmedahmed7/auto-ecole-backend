package service

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/ahmedhachicha/workers/internal/domain"
	"github.com/ahmedhachicha/workers/internal/port"
)

type AuthService struct {
	repo port.UserRepository
}

func NewAuthService(repo port.UserRepository) *AuthService {
	return &AuthService{repo: repo}
}

func jwtSecret() []byte {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		s = "change-me-in-production"
	}
	return []byte(s)
}

func issueToken(userID, email string) (string, error) {
	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(jwtSecret())
}

func (s *AuthService) Signup(name, lastname, email, password string) (domain.User, string, error) {
	if name == "" || lastname == "" || email == "" || password == "" {
		return domain.User{}, "", errors.New("nom, email et mot de passe requis")
	}
	if len(password) < 6 {
		return domain.User{}, "", errors.New("le mot de passe doit contenir au moins 6 caractères")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, "", err
	}
	u := domain.User{
		ID:           newID(),
		Name:         name,
		LastName:     lastname,
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
	}
	saved, err := s.repo.Save(u)
	if err != nil {
		return domain.User{}, "", errors.New("cet email est déjà utilisé")
	}
	token, err := issueToken(saved.ID, saved.Email)
	return saved, token, err
}

func (s *AuthService) Login(email, password string) (domain.User, string, error) {
	if email == "" || password == "" {
		return domain.User{}, "", errors.New("email et mot de passe requis")
	}
	u, err := s.repo.FindByEmail(email)
	if err != nil {
		return domain.User{}, "", errors.New("email ou mot de passe incorrect")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return domain.User{}, "", errors.New("email ou mot de passe incorrect")
	}
	token, err := issueToken(u.ID, u.Email)
	return u, token, err
}
