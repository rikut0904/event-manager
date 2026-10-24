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

// UserProfile contains the Clerk-managed fields that Event Manager mirrors
// locally for authorization and application queries.
type UserProfile struct {
	Subject   string
	Email     string
	Name      string
	Username  string
	AvatarURL string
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

func (c *Client) Profile(ctx context.Context, subject string) (UserProfile, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return UserProfile{}, ErrInvalidToken
	}
	profile, err := c.users.Get(ctx, subject)
	if err != nil || profile.PrimaryEmailAddressID == nil {
		return UserProfile{}, ErrInvalidToken
	}
	if profile.ID != "" && profile.ID != subject {
		return UserProfile{}, ErrInvalidToken
	}

	email := ""
	for _, address := range profile.EmailAddresses {
		if address != nil && address.ID == *profile.PrimaryEmailAddressID {
			email = strings.TrimSpace(address.EmailAddress)
			break
		}
	}
	if email == "" {
		return UserProfile{}, ErrInvalidToken
	}

	name := strings.TrimSpace(strings.Join(nonEmpty(
		value(profile.FirstName),
		value(profile.LastName),
	), " "))

	return UserProfile{
		Subject:   subject,
		Email:     email,
		Name:      name,
		Username:  value(profile.Username),
		AvatarURL: value(profile.ImageURL),
	}, nil
}

func value(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func nonEmpty(values ...string) []string {
	result := make([]string, 0, len(values))
	for _, item := range values {
		if item != "" {
			result = append(result, item)
		}
	}
	return result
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
