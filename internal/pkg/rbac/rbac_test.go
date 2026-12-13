package rbac_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/hitesh22rana/chronoverse/internal/pkg/rbac"
)

func TestAuthorize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		membership  rbac.Membership
		workspaceID string
		perm        rbac.Permission
		wantErr     error
	}{
		{
			name:        "admin manages secrets",
			membership:  rbac.Membership{WorkspaceID: "ws-1", PrincipalID: "u-1", Role: rbac.RoleAdmin},
			workspaceID: "ws-1",
			perm:        rbac.PermSecretsManage,
		},
		{
			name:        "operator schedules jobs",
			membership:  rbac.Membership{WorkspaceID: "ws-1", PrincipalID: "u-2", Role: rbac.RoleOperator},
			workspaceID: "ws-1",
			perm:        rbac.PermJobSchedule,
		},
		{
			name:        "operator cannot manage secrets",
			membership:  rbac.Membership{WorkspaceID: "ws-1", PrincipalID: "u-2", Role: rbac.RoleOperator},
			workspaceID: "ws-1",
			perm:        rbac.PermSecretsManage,
			wantErr:     rbac.ErrForbidden,
		},
		{
			name:        "viewer cannot write workflows",
			membership:  rbac.Membership{WorkspaceID: "ws-1", PrincipalID: "u-3", Role: rbac.RoleViewer},
			workspaceID: "ws-1",
			perm:        rbac.PermWorkflowWrite,
			wantErr:     rbac.ErrForbidden,
		},
		{
			name:        "cross-workspace membership rejected",
			membership:  rbac.Membership{WorkspaceID: "ws-2", PrincipalID: "u-1", Role: rbac.RoleAdmin},
			workspaceID: "ws-1",
			perm:        rbac.PermWorkflowRead,
			wantErr:     rbac.ErrUnauthorized,
		},
		{
			name:        "unknown role rejected",
			membership:  rbac.Membership{WorkspaceID: "ws-1", PrincipalID: "u-1", Role: "OWNER"},
			workspaceID: "ws-1",
			perm:        rbac.PermWorkflowRead,
			wantErr:     rbac.ErrInvalidRole,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := rbac.Authorize(tc.membership, tc.workspaceID, tc.perm)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Authorize() err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestAPIKeyLifecycle(t *testing.T) {
	t.Parallel()

	plaintext, record, err := rbac.GenerateAPIKey("key-1", "ws-1", rbac.PermWorkflowRead, rbac.PermJobSchedule)
	if err != nil {
		t.Fatalf("GenerateAPIKey() err = %v", err)
	}
	if !strings.HasPrefix(plaintext, record.Prefix+"_") {
		t.Fatalf("plaintext %q missing prefix %q", plaintext, record.Prefix)
	}

	if err := rbac.VerifyAPIKey(plaintext, record, "ws-1", rbac.PermJobSchedule); err != nil {
		t.Fatalf("VerifyAPIKey(valid) err = %v", err)
	}

	if err := rbac.VerifyAPIKey(plaintext, record, "ws-1", rbac.PermSecretsManage); !errors.Is(err, rbac.ErrForbidden) {
		t.Fatalf("VerifyAPIKey(missing scope) err = %v, want ErrForbidden", err)
	}

	if err := rbac.VerifyAPIKey(plaintext, record, "ws-2", rbac.PermJobSchedule); !errors.Is(err, rbac.ErrUnauthorized) {
		t.Fatalf("VerifyAPIKey(wrong workspace) err = %v, want ErrUnauthorized", err)
	}

	if err := rbac.VerifyAPIKey(plaintext+"x", record, "ws-1", rbac.PermJobSchedule); !errors.Is(err, rbac.ErrUnauthorized) {
		t.Fatalf("VerifyAPIKey(tampered) err = %v, want ErrUnauthorized", err)
	}
}
