package clerk

import (
	"context"
	"errors"
	"net/http"
	"strings"

	clerkSDK "github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/jwks"
	"github.com/clerk/clerk-sdk-go/v2/jwt"
	"github.com/clerk/clerk-sdk-go/v2/user"
)

var ErrInvalidToken = errors.New("Clerkセッションが無効です")

type Config struct {
	SecretKey         string
	Audience          string
	AuthorizedParties []string
}

type Claims struct {
	Subject string
}

type Client struct {
	config Config
	jwks   *jwks.Client
	users  *user.Client
}

func New(config Config) (*Client, error) {
	if strings.TrimSpace(config.SecretKey) == "" {
		return nil, errors.New("CLERK_SECRET_KEYが設定されていません")
	}
	configValue := &clerkSDK.ClientConfig{BackendConfig: clerkSDK.BackendConfig{
		HTTPClient: http.DefaultClient,
		Key:        clerkSDK.String(config.SecretKey),
	}}
	return &Client{
		config: config,
		jwks:   jwks.NewClient(configValue),
		users:  user.NewClient(configValue),
	}, nil
}

func (c *Client) Email(ctx context.Context, subject string) (string, error) {
	profile, err := c.users.Get(ctx, subject)
	if err != nil || profile.PrimaryEmailAddressID == nil {
		return "", ErrInvalidToken
	}
	for _, address := range profile.EmailAddresses {
		if address != nil && address.ID == *profile.PrimaryEmailAddressID {
			return strings.TrimSpace(address.EmailAddress), nil
		}
	}
	return "", ErrInvalidToken
}

func (c *Client) Verify(ctx context.Context, token string) (Claims, error) {
	if strings.TrimSpace(token) == "" {
		return Claims{}, ErrInvalidToken
	}
	verified, err := jwt.Verify(ctx, &jwt.VerifyParams{
		Token:      token,
		JWKSClient: c.jwks,
		AuthorizedPartyHandler: func(party string) bool {
			if len(c.config.AuthorizedParties) == 0 {
				return true
			}
			for _, allowed := range c.config.AuthorizedParties {
				if party == allowed {
					return true
				}
			}
			return false
		},
	})
	if err != nil || verified.Subject == "" {
		return Claims{}, ErrInvalidToken
	}
	if c.config.Audience != "" && !contains(verified.Audience, c.config.Audience) {
		return Claims{}, ErrInvalidToken
	}
	return Claims{Subject: verified.Subject}, nil
}

func contains(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}
