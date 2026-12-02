package access

import (
	"context"
	"strings"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// OrganizationScope enforces workspace-local visibility for authenticated users.
// Cross-workspace access continues to use explicit sharing grants.
type OrganizationScope struct {
	KnowledgeBases interfaces.KBVisibilityService
	Agents         interfaces.AgentVisibilityService
	Tree           interfaces.OrgTreeService
}

func WithOrganizationScope(ctx context.Context, scope OrganizationScope) context.Context {
	return context.WithValue(ctx, types.OrganizationScopeContextKey, scope)
}

func OrganizationScopeFromContext(ctx context.Context) OrganizationScope {
	scope, _ := ctx.Value(types.OrganizationScopeContextKey).(OrganizationScope)
	return scope
}

func isOrganizationScopeUser(caller types.Caller) bool {
	return caller.UserID != "" && !types.IsSyntheticUserID(caller.UserID)
}

func isOrganizationScopePrivileged(ctx context.Context) bool {
	user, _ := ctx.Value(types.UserContextKey).(*types.User)
	return types.IsPlatformPrivilegedUser(user)
}

func (s OrganizationScope) KBPermission(ctx context.Context, caller types.Caller, id string, required types.OrgMemberRole) (types.OrgMemberRole, error) {
	if s.KnowledgeBases == nil || !isOrganizationScopeUser(caller) || isOrganizationScopePrivileged(ctx) {
		return types.OrgRoleAdmin, nil
	}
	if required == types.OrgRoleViewer {
		ok, err := s.KnowledgeBases.CanAccessKB(ctx, caller.UserID, caller.TenantID, id, false)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", ErrForbidden
		}
	}
	ok, err := s.KnowledgeBases.CanManageKB(ctx, caller.UserID, caller.TenantID, id, false)
	if err != nil {
		return "", err
	}
	if ok {
		return types.OrgRoleAdmin, nil
	}
	if required == types.OrgRoleViewer {
		return types.OrgRoleViewer, nil
	}
	return "", ErrForbidden
}

// AgentPermission checks the local agent identity before applying a same-tenant
// policy. The caller must resolve a cross-tenant share separately.
func (s OrganizationScope) AgentPermission(ctx context.Context, agent *types.CustomAgent, manage bool) (bool, error) {
	if agent == nil {
		return false, nil
	}
	caller := types.CallerFromContext(ctx)
	if s.Agents == nil || !isOrganizationScopeUser(caller) {
		return true, nil
	}
	if caller.TenantID != agent.TenantID {
		return false, nil
	}
	privileged := isOrganizationScopePrivileged(ctx)
	if manage {
		return s.Agents.CanManageAgent(ctx, caller.UserID, caller.TenantID, agent.ID, privileged)
	}
	return s.Agents.CanAccessAgent(ctx, caller.UserID, caller.TenantID, agent.ID, privileged)
}

type resourceVisibilityContextKey struct{}

type ResourceVisibility struct {
	Visibility     string
	OrganizationID string
}

// WithResourceVisibility puts an already validated update on the immediate
// service call so the visibility and ordinary settings are saved together.
func WithResourceVisibility(ctx context.Context, visibility, organizationID string) context.Context {
	return context.WithValue(ctx, resourceVisibilityContextKey{}, ResourceVisibility{
		Visibility: visibility, OrganizationID: organizationID,
	})
}

func ResourceVisibilityFromContext(ctx context.Context) (ResourceVisibility, bool) {
	value, ok := ctx.Value(resourceVisibilityContextKey{}).(ResourceVisibility)
	return value, ok
}

func (s OrganizationScope) CanSelectOrganization(ctx context.Context, id string) bool {
	caller := types.CallerFromContext(ctx)
	if id == "" || s.Tree == nil || caller.TenantID == 0 {
		return false
	}
	target, err := s.Tree.GetNode(ctx, id, caller.TenantID)
	if err != nil || target == nil {
		return false
	}
	if isOrganizationScopePrivileged(ctx) || caller.Role.HasPermission(types.TenantRoleAdmin) {
		return true
	}
	if !isOrganizationScopeUser(caller) {
		return false
	}
	orgs, err := s.Tree.GetUserOrganizations(ctx, caller.UserID, caller.TenantID)
	if err != nil {
		return false
	}
	for _, org := range orgs {
		if org != nil && (org.ID == id || org.Path != "" && strings.HasPrefix(target.Path, org.Path+"/")) {
			return true
		}
	}
	return false
}
