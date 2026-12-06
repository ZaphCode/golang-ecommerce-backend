package auth

import (
	"context"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/google/uuid"
)

//* Services

type JWTService interface {
	CreateToken(claims Claims, exp time.Duration, secret string) (string, error)
	DecodeToken(jwtoken string, secret string) (*Claims, error)
}

type OAuthService interface {
	GetOAuthUser(ctx context.Context, code string) (*domain.User, error)
	GetOAuthUrl() string
}

//* Models

type Claims struct {
	ID   uuid.UUID `json:"id"`
	Role string    `json:"role"`
}

//* OAuth providers

const (
	GoogleProvider  = "google"
	DiscordProvider = "discord"
	GithubProvider  = "github"
)

func GetOAuthProviders() []string {
	return []string{GoogleProvider, DiscordProvider, GithubProvider}
}
