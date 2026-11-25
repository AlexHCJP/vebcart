package domain

import (
	"fmt"
	"time"
	"vebinar22/pkg/config"

	"github.com/golang-jwt/jwt/v5"
)

type Tokens struct {
	AccessToken string `json:"access_token"`
}

type CustomClaimsExample struct {
	UserId int `json:"user_id"`
	jwt.RegisteredClaims
}

func GenerateToken(userID int) (string, error) {
	t := jwt.New(jwt.SigningMethodHS256)

	t.Claims = &CustomClaimsExample{
		userID,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 1)),
		},
	}

	return t.SignedString(config.AppConfig.SecretKey)
}

func ParseToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaimsExample{}, func(token *jwt.Token) (interface{}, error) {
		return config.AppConfig.SecretKey, nil
	})

	fmt.Println(token.Claims.(*CustomClaimsExample).UserId)

	return token, err
}
