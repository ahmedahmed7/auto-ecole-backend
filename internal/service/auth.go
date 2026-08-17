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

func (s *AuthService) Signup(nom, prenom, cin, email, numTelephone string, dateNaissance time.Time, password string) (domain.Utilisateur, string, error) {
	if nom == "" || prenom == "" || cin == "" || email == "" || password == "" {
		return domain.Utilisateur{}, "", errors.New("nom, prenom, cin, email et mot de passe requis")
	}
	if dateNaissance.IsZero() {
		return domain.Utilisateur{}, "", errors.New("date de naissance requise")
	}
	if len(password) < 6 {
		return domain.Utilisateur{}, "", errors.New("le mot de passe doit contenir au moins 6 caractères")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.Utilisateur{}, "", err
	}
	emailPtr := email
	u := domain.Utilisateur{
		ID:            newID(),
		RoleType:      "utilisateur",
		Nom:           nom,
		Prenom:        prenom,
		DateNaissance: dateNaissance,
		Cin:           cin,
		Email:         &emailPtr,
		NumTelephone:  numTelephone,
		Roles:         []string{"ROLE_USER"},
		Password:      string(hash),
	}
	saved, err := s.repo.Save(u)
	if err != nil {
		return domain.Utilisateur{}, "", errors.New("cet email est déjà utilisé")
	}
	token, err := issueToken(saved.ID, email)
	return saved, token, err
}

func (s *AuthService) Login(email, password string) (domain.Utilisateur, string, error) {
	if email == "" || password == "" {
		return domain.Utilisateur{}, "", errors.New("email et mot de passe requis")
	}
	u, err := s.repo.FindByEmail(email)
	if err != nil {
		return domain.Utilisateur{}, "", errors.New("email ou mot de passe incorrect")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return domain.Utilisateur{}, "", errors.New("email ou mot de passe incorrect")
	}
	tokenEmail := email
	if u.Email != nil {
		tokenEmail = *u.Email
	}
	token, err := issueToken(u.ID, tokenEmail)
	return u, token, err
}
