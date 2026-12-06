package httpapi

import (
	"context"

	"databasus-backend/internal/modules/users"
	"databasus-backend/internal/modules/workspaces/internal/access"
	"databasus-backend/internal/modules/workspaces/internal/invitations"
)

func (h *Handler) ListWorkspaceInvitations(
	ctx context.Context,
	request ListWorkspaceInvitationsRequestObject,
) (ListWorkspaceInvitationsResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, err
	}

	page, err := h.invitations.ListInvitations(ctx, actor, invitations.InvitationListQuery{
		WorkspaceID: request.Params.WorkspaceId,
		Limit:       request.Params.Limit,
		After:       request.Params.After,
	})
	if err != nil {
		return nil, err
	}

	items := make([]WorkspaceInvitation, 0, len(page.Invitations))
	for _, invitation := range page.Invitations {
		items = append(items, toInvitationBody(invitation))
	}

	return ListWorkspaceInvitations200JSONResponse{Items: items, NextCursor: page.NextCursor}, nil
}

func (h *Handler) CreateWorkspaceInvitation(
	ctx context.Context,
	request CreateWorkspaceInvitationRequestObject,
) (CreateWorkspaceInvitationResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, err
	}

	var email *string

	if request.Body.Email != nil {
		address := string(*request.Body.Email)
		email = &address
	}

	created, err := h.invitations.CreateInvitation(ctx, actor, invitations.Creation{
		WorkspaceID:   request.Body.WorkspaceId,
		Role:          access.Role(request.Body.Role),
		TemporaryName: request.Body.TemporaryName,
		Email:         email,
	})
	if err != nil {
		return nil, err
	}

	invitationBody := toInvitationBody(created.Invitation)
	response := CreateWorkspaceInvitation201JSONResponse{
		Id:            invitationBody.Id,
		WorkspaceId:   invitationBody.WorkspaceId,
		Role:          invitationBody.Role,
		TemporaryName: invitationBody.TemporaryName,
		CreatedAt:     invitationBody.CreatedAt,
		ExpiresAt:     invitationBody.ExpiresAt,
		Token:         created.Token,
		EmailDelivery: nil,
	}

	if created.EmailDelivery != nil {
		delivery := CreatedWorkspaceInvitationEmailDelivery(*created.EmailDelivery)
		response.EmailDelivery = &delivery
	}

	return response, nil
}

func (h *Handler) RevokeWorkspaceInvitation(
	ctx context.Context,
	request RevokeWorkspaceInvitationRequestObject,
) (RevokeWorkspaceInvitationResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, err
	}

	err = h.invitations.RevokeInvitation(ctx, actor, request.WorkspaceInvitationId)
	if err != nil {
		return nil, err
	}

	return RevokeWorkspaceInvitation204Response{}, nil
}

func (h *Handler) CheckWorkspaceInvitation(
	ctx context.Context,
	request CheckWorkspaceInvitationRequestObject,
) (CheckWorkspaceInvitationResponseObject, error) {
	if request.Body.Token == nil {
		return nil, invitations.ErrInvitationNotUsable
	}

	checked, err := h.invitations.CheckInvitation(ctx, *request.Body.Token)
	if err != nil {
		return nil, err
	}

	return CheckWorkspaceInvitation200JSONResponse{
		WorkspaceName: checked.WorkspaceName,
		TemporaryName: checked.TemporaryName,
	}, nil
}

func toInvitationBody(invitation invitations.Invitation) WorkspaceInvitation {
	return WorkspaceInvitation{
		Id:            invitation.ID,
		WorkspaceId:   invitation.WorkspaceID,
		Role:          AssignableWorkspaceRole(invitation.Role),
		TemporaryName: invitation.TemporaryName,
		CreatedAt:     invitation.CreatedAt,
		ExpiresAt:     invitation.ExpiresAt,
	}
}
