package httpapi

import (
	"context"

	"databasus-backend/internal/modules/storages/internal/storage"
	"databasus-backend/internal/modules/users"
)

func (h *Handler) TestStorage(
	ctx context.Context,
	request TestStorageRequestObject,
) (TestStorageResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, err
	}

	testResult, err := h.connectionTests.TestStorage(
		ctx,
		actor,
		request.StorageId,
		getStringOrEmpty(request.Params.ProbeRevision),
	)
	if err != nil {
		return nil, err
	}

	return TestStorage200JSONResponse(toTestResultBody(testResult)), nil
}

func (h *Handler) TestStorageSettings(
	ctx context.Context,
	request TestStorageSettingsRequestObject,
) (TestStorageSettingsResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, err
	}

	settings, err := toProviderSettings(request.Body.Settings)
	if err != nil {
		return nil, err
	}

	testResult, err := h.connectionTests.TestSettings(ctx, actor, storage.SettingsTest{
		WorkspaceID: request.Body.WorkspaceId,
		StorageID:   request.Body.StorageId,
		Settings:    settings,
	})
	if err != nil {
		return nil, err
	}

	return TestStorageSettings200JSONResponse(toTestResultBody(testResult)), nil
}

func toTestResultBody(testResult storage.TestResult) StorageTestResult {
	var code *StorageTestResultFailureCode
	if testResult.IsLockFailure {
		value := StorageTestResultFailureCodeOBJECTLOCKVERIFICATIONFAILED
		code = &value
	}
	var stage *StorageTestResultMultipartStage
	if testResult.MultipartStage != "" {
		stage = new(StorageTestResultMultipartStage(testResult.MultipartStage))
	}

	return StorageTestResult{
		FailureCode:    code,
		MultipartStage: stage,
		IsConnected:    testResult.IsConnected,
		Error:          toOptionalString(testResult.Error),
	}
}
