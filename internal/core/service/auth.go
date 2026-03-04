package service

import (
	"context"
	"errors"

	"github.com/yehezkiel1086/go-jwt-auth/internal/adapter/config"
	"github.com/yehezkiel1086/go-jwt-auth/internal/core/port"
	"github.com/yehezkiel1086/go-jwt-auth/internal/core/util"
)

type AuthService struct {
	conf     *config.JWT
	userRepo port.UserRepository
}

func NewAuthService(conf *config.JWT, userRepo port.UserRepository) *AuthService {
	return &AuthService{conf: conf, userRepo: userRepo}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", "", errors.New("invalid credentials")
	}

	if err := util.ComparePassword(user.Password, password); err != nil {
		return "", "", errors.New("invalid credentials")
	}

	accessToken, err := util.GenerateToken("access", user, s.conf)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := util.GenerateToken("refresh", user, s.conf)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (string, string, error) {
	claims, err := util.ParseToken(refreshToken, s.conf.RefreshTokenSecret)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	user, err := s.userRepo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return "", "", errors.New("user not found")
	}

	accessToken, err := util.GenerateToken("access", user, s.conf)
	if err != nil {
		return "", "", err
	}

	newRefreshToken, err := util.GenerateToken("refresh", user, s.conf)
	if err != nil {
		return "", "", err
	}

	return accessToken, newRefreshToken, nil
}

func (s *AuthService) Logout(ctx context.Context, accessToken string) error {
	_, err := util.ParseToken(accessToken, s.conf.AccessTokenSecret)
	if err != nil {
		return errors.New("invalid access token")
	}
	return nil
}
