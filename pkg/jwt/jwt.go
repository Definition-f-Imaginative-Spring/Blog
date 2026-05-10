package jwt

import (
	"Blog/pkg/config"
	appErr "Blog/pkg/errors"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrTokenInvalid = appErr.NewDefault(appErr.CodeInvalidToken)
	ErrTokenExpired = appErr.NewDefault(appErr.CodeTokenExpired)
)

const (
	tokenTypeAccess  = "access"
	tokenTypeRefresh = "refresh"
)

// GenerateToken 生成访问令牌和刷新令牌
func GenerateToken(userID int, username string, roles []string) (accessToken, refreshToken string, err error) {
	accessToken, err = GenerateAccessToken(userID, username, roles)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = GenerateRefreshToken(userID, username, roles)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// ParseToken 解析 JWT
func ParseToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Get().JWT.Secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	} else {
		return nil, ErrTokenInvalid
	}
}

// ParseTokenAllowExpired 解析过期的token
func ParseTokenAllowExpired(tokenString string) (*CustomClaims, error) {
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	token, err := parser.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Get().JWT.Secret), nil
	})
	if err != nil {
		return nil, ErrTokenInvalid
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, ErrTokenInvalid
}

// RefreshToken 验证刷新令牌并返回用户ID
func RefreshToken(refreshToken string) (int, error) {
	claims, err := ParseToken(refreshToken)
	if err != nil {
		return 0, err
	}

	if claims.TokenType != tokenTypeRefresh {
		if claims.TokenType != "" {
			return 0, ErrTokenInvalid
		}

		cfg := config.Get().JWT
		if claims.ExpiresAt == nil || claims.IssuedAt == nil {
			return 0, ErrTokenInvalid
		}

		tokenTTL := claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time)
		if tokenTTL < time.Duration(cfg.RefreshHours)*time.Hour {
			return 0, ErrTokenInvalid
		}
	}

	return claims.UserID, nil
}

// GenerateAccessToken 生成访问令牌
func GenerateAccessToken(userID int, username string, roles []string) (string, error) {
	cfg := config.Get().JWT
	expiresIn := time.Duration(cfg.ExpireHours) * time.Hour
	claims := CustomClaims{
		UserID:    userID,
		Username:  username,
		Roles:     roles,
		TokenType: tokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.Secret))
}

// GenerateRefreshToken 生成刷新令牌
func GenerateRefreshToken(userID int, username string, roles []string) (string, error) {
	cfg := config.Get().JWT
	refreshIn := time.Duration(cfg.RefreshHours) * time.Hour
	claims := CustomClaims{
		UserID:    userID,
		Username:  username,
		Roles:     roles,
		TokenType: tokenTypeRefresh,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(refreshIn)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.Secret))
}
