package auth

import (
	"bike-backend/internal/models"
	"bike-backend/pkg/jwt"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo   *Repository
	secret string
}

func NewService(repo *Repository, secret string) *Service {
	return &Service{
		repo:   repo,
		secret: secret,
	}
}

func (s *Service) Signup(req *SignupRequest) error {
	existingUser, _ := s.repo.GetUserByEmail(req.Email)
	if existingUser != nil {
		return errors.New("User already Exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := models.User{
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	return s.repo.CreateUser(&user)
}

func (s *Service) Login(req *LoginRequest) (string, string, error) {
	user, err := s.repo.GetUserByEmail(req.Email)

	if err != nil {
		return "", "", errors.New("Invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	)

	if err != nil {
		return "", "", errors.New("Invalid email or password")
	}

	accessToken, err := jwt.GenerateToken(
		user.ID.String(),
		user.Role,
		s.secret,
	)
	if err != nil {
		return "", "", err
	}
	refreshToken := jwt.GenerateRefreshToken()

	refreshTokenModel := models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(time.Hour * 24 * 7),
	}

	err = s.repo.SaveRefreshToken(&refreshTokenModel)
	if err != nil {
		return "", "", nil
	}
	return accessToken, refreshToken, nil
}

func (s *Service) RefreshToken(req *RefreshRequest) (string, error) {

	refreshToken, err := s.repo.GetRefreshToken(req.RefreshToken)

	if err != nil {
		return "", errors.New("invalid refresh token")
	}

	if time.Now().After(refreshToken.ExpiresAt) {
		return "", errors.New("refresh token expired")
	}

	user, err := s.repo.GetUserByID(refreshToken.UserID.String())

	if err != nil {
		return "", errors.New("user not found")
	}

	accessToken, err := jwt.GenerateToken(
		user.ID.String(),
		user.Role,
		s.secret,
	)

	if err != nil {
		return "", err
	}

	return accessToken, nil
}

func (s *Service) LogOut(req *LogOutRequest) error {
	_, err := s.repo.GetRefreshToken(req.RefreshToken)

	if err != nil {
		return errors.New("Invalid refresh token")
	}

	return s.repo.DeleteRefreshToken(req.RefreshToken)
}
