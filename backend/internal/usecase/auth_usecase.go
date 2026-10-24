package usecase

import (
	"context"
	"errors"
	"strings"

	"backend/internal/domain"
	"backend/internal/interface/repository"
	"gorm.io/gorm"
)

type AuthUsecase interface {
	LinkConnpass(ctx context.Context, userID, connpassID string) error
	SyncClerkUser(ctx context.Context, subject, email, name, username, avatarURL string) (*domain.User, error)
	GetUser(ctx context.Context, userID string) (*domain.User, error)
}

type authUsecase struct {
	userRepo repository.UserRepository
}

func NewAuthUsecase(userRepo repository.UserRepository) AuthUsecase {
	return &authUsecase{userRepo: userRepo}
}

func (u *authUsecase) LinkConnpass(ctx context.Context, userID, connpassID string) error {
	connpassID = strings.TrimSpace(connpassID)
	if connpassID == "" {
		return errors.New("connpass IDは必須です")
	}

	return u.userRepo.UpdateConnpassID(ctx, userID, connpassID)
}

func (u *authUsecase) SyncClerkUser(ctx context.Context, subject, email, name, username, avatarURL string) (*domain.User, error) {
	subject = strings.TrimSpace(subject)
	email = strings.TrimSpace(email)
	name = strings.TrimSpace(name)
	username = strings.TrimSpace(username)
	avatarURL = strings.TrimSpace(avatarURL)
	if subject == "" || email == "" {
		return nil, errors.New("Clerkユーザー情報が不正です")
	}

	user, err := u.userRepo.FindByID(ctx, subject)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		user = &domain.User{
			ID:        subject,
			Email:     email,
			Name:      name,
			Username:  username,
			AvatarURL: avatarURL,
		}
	} else if err != nil {
		return nil, err
	} else {
		user.Email = email
		if name != "" {
			user.Name = name
		}
		if username != "" {
			user.Username = username
		}
		if avatarURL != "" {
			user.AvatarURL = avatarURL
		}
	}
	if err := u.userRepo.Save(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (u *authUsecase) GetUser(ctx context.Context, userID string) (*domain.User, error) {
	return u.userRepo.FindByID(ctx, userID)
}
