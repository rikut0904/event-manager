package usecase

import (
	"context"
	"errors"
	"testing"

	"backend/internal/domain"
	"gorm.io/gorm"
)

type authRepositoryMock struct {
	user    *domain.User
	findErr error
	saved   *domain.User
}

func (m *authRepositoryMock) Save(_ context.Context, user *domain.User) error {
	m.saved = user
	return nil
}

func (m *authRepositoryMock) FindByID(context.Context, string) (*domain.User, error) {
	return m.user, m.findErr
}

func (m *authRepositoryMock) UpdateConnpassID(context.Context, string, string) error {
	return nil
}

func TestAuthUsecase_SyncClerkUser_CreatesWhenNotFound(t *testing.T) {
	repo := &authRepositoryMock{findErr: gorm.ErrRecordNotFound}
	uc := NewAuthUsecase(repo)

	user, err := uc.SyncClerkUser(context.Background(), "clerk-user-1", "user@example.com", "Example User", "example-user", "https://example.com/avatar.png")
	if err != nil {
		t.Fatalf("SyncClerkUser() error = %v", err)
	}
	if user == nil || repo.saved == nil || repo.saved.ID != "clerk-user-1" {
		t.Fatalf("user was not created: user=%+v saved=%+v", user, repo.saved)
	}
	if repo.saved.Name != "Example User" || repo.saved.Username != "example-user" || repo.saved.AvatarURL != "https://example.com/avatar.png" {
		t.Fatalf("Clerk profile was not synced: saved=%+v", repo.saved)
	}
}

func TestAuthUsecase_SyncClerkUser_ReturnsUnexpectedFindError(t *testing.T) {
	findErr := errors.New("database connection failed")
	repo := &authRepositoryMock{findErr: findErr}
	uc := NewAuthUsecase(repo)

	user, err := uc.SyncClerkUser(context.Background(), "clerk-user-1", "user@example.com", "", "", "")
	if !errors.Is(err, findErr) {
		t.Fatalf("error = %v, want %v", err, findErr)
	}
	if user != nil || repo.saved != nil {
		t.Fatalf("unexpected upsert after repository error: user=%+v saved=%+v", user, repo.saved)
	}
}

func TestAuthUsecase_SyncClerkUser_PreservesEventManagerFields(t *testing.T) {
	repo := &authRepositoryMock{user: &domain.User{
		ID:         "clerk-user-1",
		Email:      "old@example.com",
		Name:       "Old Name",
		Username:   "old-name",
		Bio:        "Event Manager bio",
		ConnpassID: "connpass-user",
	}}
	uc := NewAuthUsecase(repo)

	user, err := uc.SyncClerkUser(context.Background(), "clerk-user-1", "new@example.com", "New Name", "new-name", "https://example.com/new.png")
	if err != nil {
		t.Fatalf("SyncClerkUser() error = %v", err)
	}
	if user.Email != "new@example.com" || user.Name != "New Name" || user.Username != "new-name" || user.AvatarURL != "https://example.com/new.png" {
		t.Fatalf("Clerk fields were not synced: user=%+v", user)
	}
	if user.Bio != "Event Manager bio" || user.ConnpassID != "connpass-user" {
		t.Fatalf("Event Manager fields were overwritten: user=%+v", user)
	}
}
