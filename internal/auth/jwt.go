package auth

import (
    "time"
    "github.com/golang-jwt/jwt/v4"
    "github.com/yourorg/qrworkflow/internal/config"
)

func GenerateToken(userID string, role string, cfg *config.Config) (string, error) {
    claims := jwt.MapClaims{
        "sub":  userID,
        "role": role,
        "exp":  time.Now().Add(cfg.JWT.Expires).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(cfg.JWT.Secret))
}

func ParseToken(tokenStr string, cfg *config.Config) (*jwt.Token, error) {
    return jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
        return []byte(cfg.JWT.Secret), nil
    })
}
