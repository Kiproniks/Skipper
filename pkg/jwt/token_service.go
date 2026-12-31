package jwt

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Config struct {
	Key      []byte
	Issuer   string
	Audience string
	TTL      time.Duration
}

type TokenService struct {
	key      []byte
	issuer   string
	audience string
	TTL      time.Duration
	now      func() time.Time
}

type AccessTokenClaims struct {
	Role   string `json:"role"`
	UserID uint
	jwt.RegisteredClaims
}

func New(cfg Config) *TokenService {
	return &TokenService{
		key:      cfg.Key,
		issuer:   cfg.Issuer,
		audience: cfg.Audience,
		TTL:      cfg.TTL,
		now:      time.Now,
	}
}

func (s *TokenService) GenerateAccessToken(userId uint, role string) (string, error) {
	now := s.now().UTC()

	claims := AccessTokenClaims{
		Role:      role,
		Issuer:    s.issuer,
		Subject:   strconv.FormatUint(uint64(userId), 10),
		Audience:  jwt.ClaimStrings{s.audience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.TTL)),
	}

	unsigToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	sigToken, err := unsigToken.SignedString(s.key)
	if err != nil {
		return "", fmt.Errorf("sign token error: %w", err)
	}

	return sigToken, nil
}

func (s *TokenService) ParseAccessToken(sigToken string) (*AccessTokenClaims, error) {
	claims := new(AccessTokenClaims)

	parsedToken, err := jwt.ParseWithClaims(
		sigToken,
		claims,
		func(token *jwt.Token) (any, error) {
			return s.key, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(s.issuer),
		jwt.WithAudience(s.audience),
		jwt.WithLeeway(5*time.Second),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, errors.New("invalid access token")
	}

	if !parsedToken.Valid {
		return nil, errors.New("invalid access token")
	}

	if claims.Subject == "" || claims.Role == "" {
		return nil, errors.New("invalid access token")
	}

	userID, err := strconv.ParseUint(claims.Subject, 10, min(63, strconv.IntSize))
	if err != nil || userID == 0 {
		return nil, errors.New("invalid access token")
	}
	claims.UserID = uint(userID)

	return claims, nil
}
