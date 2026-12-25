package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/alive1258/restaurant-management-api/config"
	"github.com/alive1258/restaurant-management-api/pkg/jwt"
	"github.com/alive1258/restaurant-management-api/pkg/password"
)

type Service struct {
	repo *Repository
	cfg  *config.Config
}

func NewService(repo *Repository, cfg *config.Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func (s *Service) Register(req RegisterRequest) (*AuthResponse, error) {
	if existing, _ := s.repo.FindByEmail(req.Email); existing != nil {
		return nil, errors.New("email already registered")
	}
	hash, err := password.Hash(req.Password)
	if err != nil {
		return nil, err
	}
	u := &User{
		Email: req.Email, PasswordHash: hash, FullName: req.FullName,
		Phone: req.Phone, IsActive: true,
	}
	if err := s.repo.CreateUser(u); err != nil {
		return nil, err
	}
	return s.issueTokens(u)
}

func (s *Service) Login(req LoginRequest) (*AuthResponse, error) {
	u, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}
	if !password.Compare(u.PasswordHash, req.Password) {
		return nil, errors.New("invalid credentials")
	}
	return s.issueTokens(u)
}

func (s *Service) issueTokens(u *User) (*AuthResponse, error) {
	var rid, bid uuid.UUID
	if u.RestaurantID != nil {
		rid = *u.RestaurantID
	}
	if u.BranchID != nil {
		bid = *u.BranchID
	}
	access, err := jwt.GenerateAccessToken(s.cfg.JWTAccessSecret, u.ID, u.Email, rid, bid, s.cfg.JWTAccessExpiry)
	if err != nil {
		return nil, err
	}
	refresh, err := jwt.GenerateRefreshToken(s.cfg.JWTRefreshSecret, u.ID, s.cfg.JWTRefreshExpiry)
	if err != nil {
		return nil, err
	}
	rt := &RefreshToken{
		UserID: u.ID, TokenHash: hashToken(refresh),
		ExpiresAt: time.Now().Add(s.cfg.JWTRefreshExpiry), Revoked: false,
	}
	if err := s.repo.SaveRefreshToken(rt); err != nil {
		return nil, err
	}
	return &AuthResponse{User: u, AccessToken: access, RefreshToken: refresh}, nil
}

func (s *Service) Refresh(req RefreshRequest) (*AuthResponse, error) {
	rt, err := s.repo.FindRefreshToken(hashToken(req.RefreshToken))
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}
	if time.Now().After(rt.ExpiresAt) {
		return nil, errors.New("refresh token expired")
	}
	u, err := s.repo.FindByID(rt.UserID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.RevokeRefreshToken(hashToken(req.RefreshToken)); err != nil {
		return nil, err
	}
	return s.issueTokens(u)
}

func (s *Service) Logout(req LogoutRequest) error {
	return s.repo.RevokeRefreshToken(hashToken(req.RefreshToken))
}