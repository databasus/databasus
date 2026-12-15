package catalog_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestPhysicalBackupAccess(t *testing.T) {
	t.Parallel()

	t.Run(
		"checks protection only for the instance admin when neither user belongs to the workspace",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			namespace := apptest.CreateLockedStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
			checks := namespace.ObserveInspections(t, catalog.Owner)
			catalog.saveStorageList(t, namespace.StorageID)
			full := catalog.seedStoredFull(
				t,
				storedFullSpec{StorageIDs: []uuid.UUID{namespace.StorageID}, Content: []byte("stored artifact")},
			)
			id := full.Copies.ArtifactID
			namespace.SetLegalHold(t, full.FileNames[0], minio.LegalHoldEnabled)
			outsider := catalog.App.SignUp(t, apptest.NewTestEmail("outsider"))
			checks.Requests.Store(0)
			catalog.call(
				t,
				catalogCall{
					Request:      apptest.PhysicalDeleteRequest(id),
					SessionToken: outsider.Token,
					StatusCode:   http.StatusNotFound,
				},
			)
			require.Zero(t, checks.Requests.Load())

			response, err := catalog.Admin.Client.DeletePhysicalBackupWithResponse(t.Context(), id)
			require.NoError(t, err)
			require.Equal(t, 409, response.StatusCode(), string(response.Body))
			require.Equal(t, apiclient.ProblemCodeBackupDeletionBlocked, response.ApplicationproblemJSON409.Code)
			require.Positive(t, checks.Requests.Load())
		},
	)

	for _, scenario := range []struct {
		name          string
		role          string
		listStatus    int
		triggerStatus int
		code          apiclient.ProblemCode
	}{
		{"allows both operations when the user owns the workspace", "OWNER", http.StatusOK, http.StatusAccepted, ""},
		{"allows both operations when the user is a workspace member", "MEMBER", http.StatusOK, http.StatusAccepted, ""},
		{"allows reading and returns 403 for changes when the user is a viewer", "VIEWER", http.StatusOK, http.StatusForbidden, apiclient.ProblemCodePermissionDenied},
		{"returns 404 for both operations when the user is not a workspace member", "OUTSIDER", http.StatusNotFound, http.StatusNotFound, apiclient.ProblemCodeNotFound},
		{"allows both operations when the user is an instance admin", "ADMIN", http.StatusOK, http.StatusAccepted, ""},
		{"returns 401 for both operations when the request has no session", "NO_SESSION", http.StatusUnauthorized, http.StatusUnauthorized, apiclient.ProblemCodeUnauthenticated},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			catalog := newCatalog(t)

			apptest.SaveBackupConfigWithStorage(t, catalog.Owner,
				apptest.StorageUse{DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID})

			session := catalog.Owner

			switch scenario.role {
			case "MEMBER":
				session = catalog.App.CreateNonAdminUser(t, catalog.Admin)
				apptest.AddWorkspaceMember(t, catalog.Owner, catalog.WorkspaceID, session.Email,
					apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)
			case "VIEWER":
				session = catalog.addViewer(t)
			case "OUTSIDER":
				session = catalog.App.CreateNonAdminUser(t, catalog.Admin)
			case "ADMIN":
				session = catalog.Admin
			case "NO_SESSION":
				session = apptest.Session{}
			}

			listResponse := catalog.call(t, catalogCall{
				Request:      apptest.PhysicalListRequest(catalog.DatabaseID, ""),
				SessionToken: session.Token, StatusCode: scenario.listStatus,
			})

			startResponse := catalog.call(t, catalogCall{
				Request:      apptest.PhysicalStartRequest(catalog.DatabaseID, "FULL"),
				SessionToken: session.Token, StatusCode: scenario.triggerStatus,
			})

			if scenario.triggerStatus >= 400 {
				var problem apiclient.Problem
				require.NoError(t, json.Unmarshal(startResponse.Body, &problem))
				assert.Equal(t, scenario.code, problem.Code)
				assert.Equal(t, backupRequests{}, catalog.getBackupRequests(t))
			}

			if scenario.listStatus >= 400 {
				var problem apiclient.Problem
				require.NoError(t, json.Unmarshal(listResponse.Body, &problem))
				assert.Equal(t, scenario.code, problem.Code)
			}
		})
	}
}
