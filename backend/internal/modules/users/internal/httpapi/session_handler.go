package httpapi

import (
	"context"

	"databasus-backend/internal/modules/users/internal/sessions"
)

func (h *Handler) ListSessions(
	ctx context.Context,
	request ListSessionsRequestObject,
) (ListSessionsResponseObject, error) {
	page, err := h.sessions.ListOwnSessions(ctx, sessions.SessionListQuery{
		Limit: request.Params.Limit,
		After: request.Params.After,
	})
	if err != nil {
		return nil, err
	}

	items := make([]Session, 0, len(page.Sessions))
	for _, listedSession := range page.Sessions {
		items = append(items, Session{
			Id:         listedSession.Session.ID,
			Device:     SessionDevice(listedSession.Session.Device),
			CreatedAt:  listedSession.Session.CreatedAt,
			LastUsedAt: listedSession.Session.LastUsedAt,
			IsCurrent:  listedSession.IsCurrent,
		})
	}

	return ListSessions200JSONResponse{Items: items, NextCursor: page.NextCursor}, nil
}

func (h *Handler) SignOut(ctx context.Context, _ SignOutRequestObject) (SignOutResponseObject, error) {
	err := h.sessions.SignOut(ctx)
	if err != nil {
		return nil, err
	}

	return SignOut204Response{Headers: SignOut204ResponseHeaders{SetCookie: newSessionCookieDeletion(ctx)}}, nil
}

func (h *Handler) SignOutEverywhere(
	ctx context.Context,
	_ SignOutEverywhereRequestObject,
) (SignOutEverywhereResponseObject, error) {
	err := h.sessions.SignOutEverywhere(ctx)
	if err != nil {
		return nil, err
	}

	return SignOutEverywhere204Response{
		Headers: SignOutEverywhere204ResponseHeaders{SetCookie: newSessionCookieDeletion(ctx)},
	}, nil
}
