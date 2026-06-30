package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/tahernurdin/wac-costing-api-go/internal/apperrors"
	"github.com/tahernurdin/wac-costing-api-go/internal/domain"
	"github.com/tahernurdin/wac-costing-api-go/internal/dto"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	db         *gorm.DB
	jwtSecret  []byte
	ttlMinutes int
	bcryptCost int

	// In-process JWT blacklist keyed by JTI → expiry time.
	// A production system would use Redis or a DB table.
	blacklistMu sync.Mutex
	blacklist   map[string]time.Time
}

func NewAuthService(db *gorm.DB, jwtSecret string, ttlMinutes, bcryptCost int) *AuthService {
	svc := &AuthService{
		db:         db,
		jwtSecret:  []byte(jwtSecret),
		ttlMinutes: ttlMinutes,
		bcryptCost: bcryptCost,
		blacklist:  make(map[string]time.Time),
	}
	return svc
}

type jwtClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (*domain.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.bcryptCost)
	if err != nil {
		return nil, err
	}
	u := &domain.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hash),
		Role:     "user",
	}
	if err := s.db.WithContext(ctx).Create(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (string, error) {
	var u domain.User
	if err := s.db.WithContext(ctx).Where("email = ?", req.Email).First(&u).Error; err != nil {
		return "", apperrors.Unauthorized()
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return "", apperrors.Unauthorized()
	}
	return s.sign(&u)
}

func (s *AuthService) Logout(tokenStr string) error {
	claims, err := s.parse(tokenStr)
	if err != nil {
		return nil // already invalid — treat as success
	}
	jti := claims.ID
	exp, _ := claims.GetExpirationTime()
	s.blacklistMu.Lock()
	s.blacklist[jti] = exp.Time
	s.blacklistMu.Unlock()
	return nil
}

func (s *AuthService) Refresh(ctx context.Context, tokenStr string) (string, error) {
	claims, err := s.parse(tokenStr)
	if err != nil {
		return "", apperrors.Unauthorized()
	}
	if s.isBlacklisted(claims.ID) {
		return "", apperrors.Unauthorized()
	}
	var u domain.User
	if err := s.db.WithContext(ctx).First(&u, claims.Subject).Error; err != nil {
		return "", apperrors.Unauthorized()
	}
	// Revoke old token.
	exp, _ := claims.GetExpirationTime()
	s.blacklistMu.Lock()
	s.blacklist[claims.ID] = exp.Time
	s.blacklistMu.Unlock()
	return s.sign(&u)
}

func (s *AuthService) GetUserByID(ctx context.Context, id uint) (*domain.User, error) {
	var u domain.User
	if err := s.db.WithContext(ctx).First(&u, id).Error; err != nil {
		return nil, apperrors.NotFound("User")
	}
	return &u, nil
}

// ValidateToken parses and validates a token string, returning claims.
// Used by the auth middleware.
func (s *AuthService) ValidateToken(tokenStr string) (*jwtClaims, error) {
	claims, err := s.parse(tokenStr)
	if err != nil {
		return nil, err
	}
	if s.isBlacklisted(claims.ID) {
		return nil, fmt.Errorf("token revoked")
	}
	return claims, nil
}

func (s *AuthService) sign(u *domain.User) (string, error) {
	now := time.Now()
	claims := jwtClaims{
		Role: u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", u.ID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(s.ttlMinutes) * time.Minute)),
			ID:        fmt.Sprintf("%d-%d", u.ID, now.UnixNano()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString(s.jwtSecret)
}

func (s *AuthService) parse(tokenStr string) (*jwtClaims, error) {
	claims := &jwtClaims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	return claims, err
}

func (s *AuthService) isBlacklisted(jti string) bool {
	s.blacklistMu.Lock()
	defer s.blacklistMu.Unlock()
	exp, ok := s.blacklist[jti]
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		delete(s.blacklist, jti)
		return false
	}
	return true
}

func (s *AuthService) TTLSeconds() int {
	return s.ttlMinutes * 60
}
