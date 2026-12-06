package httpapi

import (
	"databasus-backend/internal/modules/workspaces/internal/auditlog"
	"databasus-backend/internal/modules/workspaces/internal/invitations"
	"databasus-backend/internal/modules/workspaces/internal/members"
	"databasus-backend/internal/modules/workspaces/internal/workspace"
)

var _ StrictServerInterface = (*Handler)(nil)

type Deps struct {
	Workspaces  *workspace.Service
	Members     *members.Service
	Invitations *invitations.Service
	AuditLog    *auditlog.Service
}

type Handler struct {
	workspaces  *workspace.Service
	members     *members.Service
	invitations *invitations.Service
	auditLog    *auditlog.Service
}

func NewHandler(deps Deps) *Handler {
	return &Handler{
		workspaces:  deps.Workspaces,
		members:     deps.Members,
		invitations: deps.Invitations,
		auditLog:    deps.AuditLog,
	}
}
