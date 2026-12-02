package container

import (
	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/handler"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"go.uber.org/dig"
)

type tenantHandlerParams struct {
	dig.In

	Tenants   interfaces.TenantService
	APIKeys   interfaces.TenantAPIKeyService
	Users     interfaces.OrgProvisioningUserService
	Members   interfaces.TenantMemberService
	Knowledge interfaces.KnowledgeBaseService
	Messages  interfaces.MessageService
	Config    *config.Config
	Settings  interfaces.SystemSettingService
	Models    interfaces.ModelService
	Tree      interfaces.OrgTreeService
	Bootstrap interfaces.TenantBootstrapService
	Invites   interfaces.TenantInvitationService
}

func newTenantHandlerWithOrganizationTree(p tenantHandlerParams) *handler.TenantHandler {
	h := handler.NewTenantHandler(p.Tenants, p.APIKeys, p.Users, p.Members, p.Knowledge, p.Messages, p.Config, p.Settings, p.Models)
	h.ConfigureOrganizationTree(p.Tree, p.Users, p.Bootstrap, p.Invites)
	return h
}
