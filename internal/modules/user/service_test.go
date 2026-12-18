package user

import (
	"context"
	"errors"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/modules/role"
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
	u *User
}

func (r *stubUserRepo) List(_ context.Context, _ string, _ int, _ string) ([]*User, error) {
	if r.u == nil {
		return nil, nil
	}
	return []*User{r.u}, nil
}
func (r *stubUserRepo) GetByID(_ context.Context, _ string) (*User, error) {
	if r.u == nil {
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
func (r *stubUserRepo) UpdatePassword(_ context.Context, _, _, _ string) error { return nil }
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
