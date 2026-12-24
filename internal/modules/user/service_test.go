package user

import (
	"context"
	"errors"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/modules/role"
	"golang.org/x/crypto/bcrypt"
)

func TestNormalizeAndValidateUsername(t *testing.T) {
	valid := []string{"admin", "john.doe", "user_01", "dev-node.2", "  Alice_1  "}
	for _, raw := range valid {
		got, err := normalizeAndValidateUsername(raw)
		if err != nil {
			t.Fatalf("expected %q to be valid, got err: %v", raw, err)
		}
		if got == "" {
			t.Fatalf("expected non-empty normalized username for %q", raw)
		}
	}

	if _, err := normalizeAndValidateUsername("   "); !errors.Is(err, ErrUsernameRequired) {
		t.Fatalf("expected ErrUsernameRequired, got %v", err)
	}

	invalid := []string{"ab", "user name", "user@host", "tên.việt", "a/b"}
	for _, raw := range invalid {
		if _, err := normalizeAndValidateUsername(raw); !errors.Is(err, ErrInvalidUsername) {
			t.Fatalf("expected ErrInvalidUsername for %q, got %v", raw, err)
		}
	}
}

type stubUserRepo struct {
	u                   *User
	updatedPasswordHash string
}

func (r *stubUserRepo) List(_ context.Context, _ string, _ int, _ string) ([]*User, error) {
	if r.u == nil {
		return nil, nil
	}
	return []*User{r.u}, nil
}
func (r *stubUserRepo) GetByID(_ context.Context, id string) (*User, error) {
	if r.u == nil || r.u.ID != id {
		return nil, ErrNotFound
	}
	return r.u, nil
}
func (r *stubUserRepo) GetByUsername(_ context.Context, _ string) (*User, error) {
	if r.u == nil {
		return nil, ErrNotFound
	}
	return r.u, nil
}
func (r *stubUserRepo) Create(_ context.Context, _ *User) error { return nil }
func (r *stubUserRepo) Update(_ context.Context, _ *User) error { return nil }
func (r *stubUserRepo) UpdatePassword(_ context.Context, id string, passwordHash string, _ string) error {
	if r.u == nil || r.u.ID != id {
		return ErrNotFound
	}
	r.updatedPasswordHash = passwordHash
	return nil
}
func (r *stubUserRepo) Delete(_ context.Context, _ string) error { return nil }

type stubRoleRepo struct{ role.Repository }

func TestService_SystemUserProtected(t *testing.T) {
	ctx := context.Background()
	sysUser := &User{ID: "u1", Username: "sysadmin", DisplayName: "System Admin", RoleID: "r1", Status: "active"}
	svc := NewService(&stubUserRepo{u: sysUser}, &stubRoleRepo{}, "sysadmin")

	got, err := svc.GetByID(ctx, "u1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if !got.IsSystem {
		t.Fatalf("expected IsSystem=true for configured system user")
	}

	if _, err := svc.Update(ctx, "u1", UpdateUserInput{
		Username:    "sysadmin",
		DisplayName: "Changed",
		RoleID:      "r1",
		Status:      "active",
	}); !errors.Is(err, ErrAdminUserProtected) {
		t.Fatalf("expected ErrAdminUserProtected on Update, got %v", err)
	}

	if err := svc.Delete(ctx, "u1"); !errors.Is(err, ErrAdminUserProtected) {
		t.Fatalf("expected ErrAdminUserProtected on Delete, got %v", err)
	}
}

func TestService_ResetPassword(t *testing.T) {
	ctx := context.Background()

	t.Run("normal user", func(t *testing.T) {
		repo := &stubUserRepo{u: &User{ID: "u2", Username: "alice", DisplayName: "Alice", RoleID: "r1", Status: "active"}}
		svc := NewService(repo, &stubRoleRepo{}, "sysadmin")

		updated, err := svc.ResetPassword(ctx, "u2", "newpass123")
		if err != nil {
			t.Fatalf("ResetPassword: %v", err)
		}
		if updated == nil || updated.ID != "u2" {
			t.Fatalf("expected updated user u2, got %#v", updated)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(repo.updatedPasswordHash), []byte("newpass123")); err != nil {
			t.Fatalf("stored hash does not match new password: %v", err)
		}
	})

	t.Run("short password", func(t *testing.T) {
		repo := &stubUserRepo{u: &User{ID: "u2", Username: "alice"}}
		svc := NewService(repo, &stubRoleRepo{}, "sysadmin")

		if _, err := svc.ResetPassword(ctx, "u2", "12345"); !errors.Is(err, ErrInvalidPassword) {
			t.Fatalf("expected ErrInvalidPassword, got %v", err)
		}
	})

	t.Run("system user", func(t *testing.T) {
		repo := &stubUserRepo{u: &User{ID: "u1", Username: "sysadmin"}}
		svc := NewService(repo, &stubRoleRepo{}, "sysadmin")

		if _, err := svc.ResetPassword(ctx, "u1", "newpass123"); !errors.Is(err, ErrAdminUserProtected) {
			t.Fatalf("expected ErrAdminUserProtected, got %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		repo := &stubUserRepo{}
		svc := NewService(repo, &stubRoleRepo{}, "sysadmin")

		if _, err := svc.ResetPassword(ctx, "missing", "newpass123"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})
}
