package rbac

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	// ErrUnauthorized indicates the principal lacks a valid membership or API key.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden indicates the principal's role lacks the required permission.
	ErrForbidden = errors.New("forbidden")
	// ErrInvalidRole indicates an unrecognized workspace role.
	ErrInvalidRole = errors.New("invalid role")
)

// Role represents a workspace-scoped access role.
type Role string

const (
	// RoleAdmin grants full workspace, secret, and workflow control.
	RoleAdmin Role = "ADMIN"
	// RoleOperator grants workflow creation/execution and log access.
	RoleOperator Role = "OPERATOR"
	// RoleViewer grants read-only access to workflows, jobs, and logs.
	RoleViewer Role = "VIEWER"
)

// Permission represents an atomic action within a workspace.
type Permission string

const (
	// PermWorkflowRead allows reading workflow definitions and status.
	PermWorkflowRead Permission = "workflow:read"
	// PermWorkflowWrite allows creating and updating workflows.
	PermWorkflowWrite Permission = "workflow:write"
	// PermWorkflowDelete allows terminating and deleting workflows.
	PermWorkflowDelete Permission = "workflow:delete"
	// PermJobSchedule allows manually triggering or canceling jobs.
	PermJobSchedule Permission = "job:schedule"
	// PermLogsRead allows reading and searching retained or live logs.
	PermLogsRead Permission = "logs:read"
	// PermSecretsManage allows creating and rotating runtime secrets.
	PermSecretsManage Permission = "secrets:manage"
	// PermWorkspaceAdmin allows managing workspace members and API keys.
	PermWorkspaceAdmin Permission = "workspace:admin"
)

var rolePermissions = map[Role][]Permission{
	RoleAdmin: {
		PermWorkflowRead,
		PermWorkflowWrite,
		PermWorkflowDelete,
		PermJobSchedule,
		PermLogsRead,
		PermSecretsManage,
		PermWorkspaceAdmin,
	},
	RoleOperator: {
		PermWorkflowRead,
		PermWorkflowWrite,
		PermJobSchedule,
		PermLogsRead,
	},
	RoleViewer: {
		PermWorkflowRead,
		PermLogsRead,
	},
}

// Membership binds a principal to a workspace with a specific role.
type Membership struct {
	WorkspaceID string
	PrincipalID string
	Role        Role
}

// APIKey represents a scoped, hashed workspace API key.
type APIKey struct {
	ID          string
	WorkspaceID string
	Prefix      string
	HashHex     string
	Scopes      []Permission
}

// ValidateRole checks whether role is a supported workspace role.
func ValidateRole(role Role) error {
	if _, ok := rolePermissions[role]; !ok {
		return fmt.Errorf("%w: %q", ErrInvalidRole, role)
	}
	return nil
}

// Authorize verifies that membership belongs to workspaceID and grants perm.
func Authorize(membership Membership, workspaceID string, perm Permission) error {
	if strings.TrimSpace(membership.WorkspaceID) == "" ||
		strings.TrimSpace(membership.PrincipalID) == "" ||
		membership.WorkspaceID != workspaceID {
		return ErrUnauthorized
	}

	perms, ok := rolePermissions[membership.Role]
	if !ok {
		return fmt.Errorf("%w: %q", ErrInvalidRole, membership.Role)
	}

	if !slices.Contains(perms, perm) {
		return fmt.Errorf("%w: role %s lacks %s", ErrForbidden, membership.Role, perm)
	}
	return nil
}

// GenerateAPIKey creates a new random workspace-scoped API key, returning the
// plaintext secret once alongside its storable hashed record.
func GenerateAPIKey(id, workspaceID string, scopes ...Permission) (plaintext string, record APIKey, err error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(workspaceID) == "" {
		return "", APIKey{}, fmt.Errorf("%w: id and workspaceID are required", ErrUnauthorized)
	}

	raw := make([]byte, 32)
	if _, randErr := rand.Read(raw); randErr != nil {
		return "", APIKey{}, fmt.Errorf("generate api key entropy: %w", randErr)
	}

	token := hex.EncodeToString(raw)
	prefix := "cvk_" + token[:8]
	plaintext = prefix + "_" + token[8:]
	sum := sha256.Sum256([]byte(plaintext))

	copiedScopes := make([]Permission, len(scopes))
	copy(copiedScopes, scopes)

	return plaintext, APIKey{
		ID:          id,
		WorkspaceID: workspaceID,
		Prefix:      prefix,
		HashHex:     hex.EncodeToString(sum[:]),
		Scopes:      copiedScopes,
	}, nil
}

// VerifyAPIKey checks plaintext against record using constant-time comparison
// and ensures the key authorizes requiredScope for workspaceID.
func VerifyAPIKey(plaintext string, record APIKey, workspaceID string, requiredScope Permission) error {
	if record.WorkspaceID == "" || record.WorkspaceID != workspaceID || record.HashHex == "" {
		return ErrUnauthorized
	}

	expected, err := hex.DecodeString(record.HashHex)
	if err != nil {
		return ErrUnauthorized
	}

	sum := sha256.Sum256([]byte(plaintext))
	if subtle.ConstantTimeCompare(sum[:], expected) != 1 {
		return ErrUnauthorized
	}

	if requiredScope != "" && !slices.Contains(record.Scopes, requiredScope) {
		return fmt.Errorf("%w: api key lacks scope %s", ErrForbidden, requiredScope)
	}
	return nil
}
