package tokens

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Issue(ctx context.Context, user *models.User) (string, error) {
	settings := services.From(ctx)
	if err := Configured(ctx); err != nil {
		return "", err
	}
	now := date.Now(ctx)
	claims := jwt.RegisteredClaims{
		Issuer:    settings.JWTIssuer,
		Audience:  jwt.ClaimStrings{settings.JWTAudience},
		Subject:   strconv.FormatInt(user.ID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(settings.JWTMinutes) * time.Minute)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(settings.JWTSecret))
}

func Configured(ctx context.Context) error {
	if len(services.From(ctx).JWTSecret) < 32 {
		return fmt.Errorf("tokens: JWT_SECRET must contain at least 32 bytes")
	}
	return nil
}

func User(r *web.Request) (*models.User, error) {
	tokenString := r.BearerToken()
	if tokenString == "" {
		return nil, nil
	}
	settings := services.From(r)
	if err := Configured(r); err != nil {
		return nil, err
	}
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(*jwt.Token) (any, error) {
		return []byte(settings.JWTSecret), nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(settings.JWTIssuer),
		jwt.WithAudience(settings.JWTAudience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithTimeFunc(func() time.Time { return date.Now(r) }),
	)
	if err != nil || !token.Valid {
		return nil, nil
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id < 1 {
		return nil, nil
	}
	user, err := model.Find[models.User](r, id)
	return auth.Found(&user, err)
}
