package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// Claims adalah struktur untuk JWT claims
type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// JWTInterface adalah interface untuk JWT operations
type JWTInterface interface {
	GenerateTokenPair(userID uint, role string) (accessToken string, refreshToken string, err error)
	ValidateAccessToken(tokenString string) (*Claims, error)
	ValidateRefreshToken(tokenString string) (*Claims, error)
}

// JWT adalah implementasi dari JWTInterface
type JWT struct {
	secretKey          string
	accessTokenExpiry  time.Duration
	refreshTokenExpiry time.Duration
}

// NewJWT membuat instance baru dari JWT
func NewJWT(secretKey string, accessTokenExpiry, refreshTokenExpiry time.Duration) *JWT {
	return &JWT{
		secretKey:          secretKey,
		accessTokenExpiry:  accessTokenExpiry,
		refreshTokenExpiry: refreshTokenExpiry,
	}
}

// GenerateTokenPair menghasilkan pasangan token (access dan refresh)
func (j *JWT) GenerateTokenPair(userID uint, role string) (accessToken string, refreshToken string, err error) {
	// Generate access token
	accessClaims := &Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.accessTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   fmt.Sprintf("access_%d", userID),
			Issuer:    "kb-finance-test",
		},
	}

	accessToken, err = jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).
		SignedString([]byte(j.secretKey))
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %v", err)
	}

	// Generate refresh token
	refreshClaims := &Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.refreshTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   fmt.Sprintf("refresh_%d", userID),
			Issuer:    "kb-finance-test",
		},
	}

	refreshToken, err = jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).
		SignedString([]byte(j.secretKey))
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %v", err)
	}

	return accessToken, refreshToken, nil
}

// ValidateAccessToken memvalidasi access token
func (j *JWT) ValidateAccessToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.secretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %v", err)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		// Check if token is expired
		if time.Now().After(claims.ExpiresAt.Time) {
			return nil, errors.New("token expired")
		}

		// Validate issuer
		if claims.Issuer != "kb-finance-test" {
			return nil, errors.New("invalid issuer")
		}

		// Validate subject prefix
		if len(claims.Subject) < 7 || claims.Subject[:7] != "access_" {
			return nil, errors.New("invalid token subject")
		}

		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// ValidateRefreshToken memvalidasi refresh token
func (j *JWT) ValidateRefreshToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.secretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse refresh token: %v", err)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		// Additional validation for refresh token
		if claims.Subject[:7] != "refresh_" {
			return nil, errors.New("invalid refresh token")
		}

		// Validate issuer
		if claims.Issuer != "kb-finance-test" {
			return nil, errors.New("invalid issuer")
		}

		return claims, nil
	}

	return nil, errors.New("invalid refresh token")
}

// Helper function untuk mendapatkan user ID dari token
func (j *JWT) GetUserIDFromToken(tokenString string) (uint, error) {
	claims, err := j.ValidateAccessToken(tokenString)
	if err != nil {
		return 0, err
	}
	return claims.UserID, nil
}

// Helper function untuk mendapatkan role dari token
func (j *JWT) GetRoleFromToken(tokenString string) (string, error) {
	claims, err := j.ValidateAccessToken(tokenString)
	if err != nil {
		return "", err
	}
	return claims.Role, nil
}

// IsTokenExpired mengecek apakah token sudah expired
func (j *JWT) IsTokenExpired(tokenString string) bool {
	claims, err := j.ValidateAccessToken(tokenString)
	if err != nil {
		return true
	}
	return time.Now().After(claims.ExpiresAt.Time)
}

// GenerateTokenSingle menghasilkan single token (untuk testing)
func (j *JWT) GenerateTokenSingle(userID uint, role string, expiry time.Duration) (string, error) {
	claims := &Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   fmt.Sprintf("single_%d", userID),
			Issuer:    "kb-finance-test",
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(j.secretKey))
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %v", err)
	}

	return token, nil
}
