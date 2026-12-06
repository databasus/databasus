package workspaces_test

import (
	"context"
	"crypto/sha256"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func createInvitation(
	t *testing.T,
	inviter apptest.Session,
	workspaceID uuid.UUID,
	role apiclient.AssignableWorkspaceRole,
	temporaryName string,
) *apiclient.CreateWorkspaceInvitationResponse {
	t.Helper()

	return submitInvitation(t, inviter, apiclient.WorkspaceInvitationCreation{
		WorkspaceId:   workspaceID,
		Role:          role,
		TemporaryName: temporaryName,
		Email:         nil,
	})
}

func createEmailedInvitation(
	t *testing.T,
	inviter apptest.Session,
	workspaceID uuid.UUID,
	email string,
) *apiclient.CreateWorkspaceInvitationResponse {
	t.Helper()

	return submitInvitation(t, inviter, apiclient.WorkspaceInvitationCreation{
		WorkspaceId:   workspaceID,
		Role:          apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
		TemporaryName: "Guest",
		Email:         new(openapi_types.Email(email)),
	})
}

func submitInvitation(
	t *testing.T,
	inviter apptest.Session,
	creation apiclient.WorkspaceInvitationCreation,
) *apiclient.CreateWorkspaceInvitationResponse {
	t.Helper()

	response, err := inviter.Client.CreateWorkspaceInvitationWithResponse(t.Context(), creation)
	require.NoError(t, err)

	return response
}

func requireInvitation(
	t *testing.T,
	inviter apptest.Session,
	workspaceID uuid.UUID,
	role apiclient.AssignableWorkspaceRole,
	temporaryName string,
) apiclient.CreatedWorkspaceInvitation {
	t.Helper()

	response := createInvitation(t, inviter, workspaceID, role, temporaryName)
	require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))

	return *response.JSON201
}

func listAllInvitations(
	t *testing.T,
	reader apptest.Session,
	workspaceID uuid.UUID,
) []apiclient.WorkspaceInvitation {
	t.Helper()

	var listedInvitations []apiclient.WorkspaceInvitation

	var after *string

	for {
		response, err := reader.Client.ListWorkspaceInvitationsWithResponse(t.Context(),
			&apiclient.ListWorkspaceInvitationsParams{WorkspaceId: workspaceID, Limit: nil, After: after})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

		listedInvitations = append(listedInvitations, response.JSON200.Items...)
		if response.JSON200.NextCursor == nil {
			return listedInvitations
		}

		after = response.JSON200.NextCursor
	}
}

func revokeInvitation(
	t *testing.T,
	actor apptest.Session,
	invitationID uuid.UUID,
) *apiclient.RevokeWorkspaceInvitationResponse {
	t.Helper()

	response, err := actor.Client.RevokeWorkspaceInvitationWithResponse(t.Context(), invitationID)
	require.NoError(t, err)

	return response
}

func checkInvitation(t *testing.T, app *apptest.App, token string) *apiclient.CheckWorkspaceInvitationResponse {
	t.Helper()

	response, err := app.NewClient(t).CheckWorkspaceInvitationWithResponse(t.Context(),
		apiclient.WorkspaceInvitationCheckRequest{Token: &token})
	require.NoError(t, err)

	return response
}

func signUpByInvitation(t *testing.T, app *apptest.App, email, token string) *apiclient.SignUpResponse {
	t.Helper()

	response, err := app.NewClient(t).SignUpWithResponse(t.Context(), apiclient.SignUpRequest{
		Email:                    openapi_types.Email(email),
		Password:                 new(apptest.TestPassword),
		Name:                     "Ivan Petrov",
		CloudflareTurnstileToken: nil,
		InvitationToken:          &token,
	})
	require.NoError(t, err)

	return response
}

func requireSignUpByInvitation(t *testing.T, app *apptest.App, email, token string) apptest.Session {
	t.Helper()

	response := signUpByInvitation(t, app, email, token)
	require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
	sessionCookie, isSessionCookieSet := apiclient.GetSessionCookie(response.HTTPResponse)
	require.True(t, isSessionCookieSet)
	require.True(t, sessionCookie.HttpOnly)
	require.NotContains(t, string(response.Body), sessionCookie.Value)
	require.NotContains(t, string(response.Body), email)
	sessionToken := sessionCookie.Value

	return apptest.Session{
		Client: app.NewSessionClient(t, sessionToken),
		UserID: response.JSON201.UserId,
		Email:  email,
		Token:  sessionToken,
	}
}

func listWorkspaceAuditMessages(t *testing.T, reader apptest.Session, workspaceID uuid.UUID) []string {
	t.Helper()

	page := listAuditEventPage(t, reader, apiclient.ListAuditEventsParams{
		WorkspaceId:  &workspaceID,
		AuthorUserId: nil,
		Limit:        new(100),
		After:        nil,
	})

	messages := make([]string, 0, len(page.Items))
	for _, event := range page.Items {
		messages = append(messages, event.Message)
	}

	return messages
}

func hashInvitationToken(token string) []byte {
	digest := sha256.Sum256([]byte(token))

	return digest[:]
}

// recordedLogs keeps the text of every log record, so a test can look for what must not be logged.
type recordedLogs struct {
	mutex   *sync.Mutex
	records *[]string
	attrs   []slog.Attr
}

func newRecordedLogs() recordedLogs {
	return recordedLogs{mutex: &sync.Mutex{}, records: &[]string{}, attrs: nil}
}

func (l recordedLogs) Enabled(context.Context, slog.Level) bool { return true }

func (l recordedLogs) Handle(_ context.Context, record slog.Record) error {
	var text strings.Builder

	text.WriteString(record.Message)

	for _, attr := range l.attrs {
		text.WriteString(" " + attr.String())
	}

	record.Attrs(func(attr slog.Attr) bool {
		text.WriteString(" " + attr.String())

		return true
	})

	l.mutex.Lock()
	defer l.mutex.Unlock()

	*l.records = append(*l.records, text.String())

	return nil
}

func (l recordedLogs) WithAttrs(attrs []slog.Attr) slog.Handler {
	return recordedLogs{mutex: l.mutex, records: l.records, attrs: append(append([]slog.Attr{}, l.attrs...), attrs...)}
}

func (l recordedLogs) WithGroup(string) slog.Handler { return l }

func (l recordedLogs) getText() string {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	return strings.Join(*l.records, "\n")
}
