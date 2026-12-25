package httpapi

import "context"

//nolint:revive // The generated strict server interface uses Api.
func (h *Handler) CreateApiToken(
	ctx context.Context,
	request CreateApiTokenRequestObject,
) (CreateApiTokenResponseObject, error) {
	issued, err := h.accounts.CreateAPIToken(ctx, request.Body.Name)
	if err != nil {
		return nil, err
	}

	var response CreateApiToken201JSONResponse
	response.Headers.CacheControl = new("no-store")
	response.Body.Id = issued.ID
	response.Body.Name = issued.Name
	response.Body.CreatedAt = issued.CreatedAt
	response.Body.Token = issued.Token

	return response, nil
}

//nolint:revive // The generated strict server interface uses Api.
func (h *Handler) ListApiTokens(
	ctx context.Context,
	request ListApiTokensRequestObject,
) (ListApiTokensResponseObject, error) {
	page, err := h.accounts.ListAPITokens(ctx, request.Params.Limit, request.Params.After)
	if err != nil {
		return nil, err
	}

	items := make([]ApiToken, len(page.Items))
	for tokenIndex, token := range page.Items {
		items[tokenIndex] = ApiToken{Id: token.ID, Name: token.Name, CreatedAt: token.CreatedAt}
	}

	return ListApiTokens200JSONResponse{Items: items, NextCursor: page.NextCursor}, nil
}

//nolint:revive // The generated strict server interface uses Api.
func (h *Handler) DeleteApiToken(
	ctx context.Context,
	request DeleteApiTokenRequestObject,
) (DeleteApiTokenResponseObject, error) {
	if err := h.accounts.DeleteAPIToken(ctx, request.ApiTokenId); err != nil {
		return nil, err
	}

	return DeleteApiToken204Response{}, nil
}
