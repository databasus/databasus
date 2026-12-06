package workspaces_test

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/mailer"
	mailpit "databasus-backend/internal/lib/mailpittest"
	containers "databasus-backend/internal/lib/testcontainers"
)

const invitationPublicURL = "https://databasus.example.com"

var invitationLinkPattern = regexp.MustCompile(`https://databasus\.example\.com/invite#([A-Za-z0-9_-]+)`)

func TestEmailWorkspaceInvitation(t *testing.T) {
	t.Parallel()

	t.Run("emails the inviter, workspace, role, expiry and the link to DATABASUS_URL", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithPublicURL(invitationPublicURL))
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Billing")
		recipient := apptest.NewTestEmail("recipient")
		inviter := findMemberOfUser(t, listAllMembers(t, admin.Client, workspace.Id), admin.UserID)

		response := createEmailedInvitation(t, admin, workspace.Id, recipient)

		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
		require.NotNil(t, response.JSON201.EmailDelivery)
		assert.Equal(t, apiclient.CreatedWorkspaceInvitationEmailDeliverySENT, *response.JSON201.EmailDelivery)
		messages := app.Mail.GetMessagesTo(recipient)
		require.Len(t, messages, 1)
		assert.Contains(t, messages[0].Subject, "Billing")
		assert.Contains(t, messages[0].HTMLBody, inviter.Name)
		assert.Contains(t, messages[0].HTMLBody, "Billing")
		assert.Contains(t, messages[0].HTMLBody, "WORKSPACE_MEMBER")
		assert.Contains(t, messages[0].HTMLBody,
			response.JSON201.ExpiresAt.UTC().Format("2 January 2006, 15:04 UTC"))
		assert.Contains(t, messages[0].HTMLBody, invitationPublicURL+"/invite#"+response.JSON201.Token)
	})

	t.Run("lets the person sign up through the emailed link with another address", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithPublicURL(invitationPublicURL), apptest.WithDefaultInstanceSettings())
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Billing")
		recipient := apptest.NewTestEmail("recipient")
		response := createEmailedInvitation(t, admin, workspace.Id, recipient)
		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
		messages := app.Mail.GetMessagesTo(recipient)
		require.Len(t, messages, 1)
		link := invitationLinkPattern.FindStringSubmatch(messages[0].HTMLBody)
		require.Len(t, link, 2)

		session := requireSignUpByInvitation(t, app, apptest.NewTestEmail("another"), link[1])

		findMemberOfUser(t, listAllMembers(t, admin.Client, workspace.Id), session.UserId)
	})

	t.Run("builds the link without a double slash when DATABASUS_URL ends with a slash", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithPublicURL(invitationPublicURL+"/"))
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Billing")
		recipient := apptest.NewTestEmail("recipient")

		response := createEmailedInvitation(t, admin, workspace.Id, recipient)

		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
		messages := app.Mail.GetMessagesTo(recipient)
		require.Len(t, messages, 1)
		assert.Contains(t, messages[0].HTMLBody, invitationPublicURL+"/invite#"+response.JSON201.Token)
		assert.NotContains(t, messages[0].HTMLBody, invitationPublicURL+"//invite")
	})

	t.Run("returns 400 for an address that is not an email and creates no invitation", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithPublicURL(invitationPublicURL))
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Billing")

		requestBody := fmt.Sprintf(
			`{"workspaceId":%q,"role":"WORKSPACE_MEMBER","temporaryName":"Guest","email":"not-an-email"}`,
			workspace.Id,
		)

		response, err := admin.Client.CreateWorkspaceInvitationWithBodyWithResponse(t.Context(),
			"application/json", strings.NewReader(requestBody))

		require.NoError(t, err)
		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
		assert.Empty(t, listAllInvitations(t, admin, workspace.Id))
		assert.Equal(t, 0, app.Mail.GetMessageCount())
	})

	t.Run("delivers through the mail server without a header taken from the workspace name", func(t *testing.T) {
		t.Parallel()

		mailpitEndpoint := containers.StartMailpit(t)
		mailpitClient := mailpit.NewClient(fmt.Sprintf("%s:%d", mailpitEndpoint.HTTP.Host, mailpitEndpoint.HTTP.Port))
		app := apptest.New(
			t,
			apptest.WithPublicURL(invitationPublicURL),
			apptest.WithInstanceMailServer(mailer.Settings{
				Host:                 mailpitEndpoint.SMTP.Host,
				Port:                 mailpitEndpoint.SMTP.Port,
				Security:             mailer.SecurityNone,
				Username:             "",
				Password:             "",
				From:                 "databasus@databasus.local",
				HeloName:             "",
				IsInsecureSkipVerify: false,
			}),
		)
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Ops\r\nBcc: attacker@example.com")
		recipient := apptest.NewTestEmail("recipient")

		response := createEmailedInvitation(t, admin, workspace.Id, recipient)

		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
		messages, err := mailpitClient.FetchMessages(t.Context())
		require.NoError(t, err)
		require.Len(t, messages, 1)
		require.Len(t, messages[0].To, 1)
		assert.Equal(t, recipient, messages[0].To[0].Address)
		assert.Empty(t, messages[0].Bcc)
		assert.Contains(t, messages[0].Subject, "Ops")
	})

	t.Run("records the address in the audit log and keeps it out of the list", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithPublicURL(invitationPublicURL))
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Billing")
		recipient := apptest.NewTestEmail("recipient")
		require.Equal(t, http.StatusCreated,
			createEmailedInvitation(t, admin, workspace.Id, recipient).StatusCode())

		listResponse, err := admin.Client.ListWorkspaceInvitationsWithResponse(t.Context(),
			&apiclient.ListWorkspaceInvitationsParams{WorkspaceId: workspace.Id, Limit: nil, After: nil})

		require.NoError(t, err)
		require.Equal(t, http.StatusOK, listResponse.StatusCode(), string(listResponse.Body))
		assert.NotContains(t, string(listResponse.Body), recipient)
		assert.Contains(t, listWorkspaceAuditMessages(t, admin, workspace.Id),
			"Invitation created: Guest as WORKSPACE_MEMBER, email requested to "+recipient)
	})

	t.Run("returns 409 email_not_configured without a mail server and creates no invitation", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithPublicURL(invitationPublicURL), apptest.WithoutMailServer())
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Billing")

		response := createEmailedInvitation(t, admin, workspace.Id, apptest.NewTestEmail("recipient"))

		requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict,
			apiclient.ProblemCodeEmailNotConfigured)
		assert.Empty(t, listAllInvitations(t, admin, workspace.Id))
	})

	t.Run("returns 409 public_url_not_configured without DATABASUS_URL and creates no invitation",
		func(t *testing.T) {
			t.Parallel()

			app := apptest.New(t)
			admin := app.CreateAdmin(t)
			workspace := apptest.CreateWorkspace(t, admin, "Billing")

			response := createEmailedInvitation(t, admin, workspace.Id, apptest.NewTestEmail("recipient"))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict,
				apiclient.ProblemCodePublicUrlNotConfigured)
			assert.Empty(t, listAllInvitations(t, admin, workspace.Id))
			assert.Equal(t, 0, app.Mail.GetMessageCount())
		})

	t.Run("keeps the invitation and answers FAILED when the mail server refuses the message", func(t *testing.T) {
		t.Parallel()

		logs := newRecordedLogs()
		app := apptest.New(t, apptest.WithPublicURL(invitationPublicURL), apptest.WithLogSink(logs))
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Billing")
		recipient := apptest.NewTestEmail("recipient")
		app.Mail.RefuseSends()

		response := createEmailedInvitation(t, admin, workspace.Id, recipient)

		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
		require.NotNil(t, response.JSON201.EmailDelivery)
		assert.Equal(t, apiclient.CreatedWorkspaceInvitationEmailDeliveryFAILED, *response.JSON201.EmailDelivery)
		assert.Len(t, listAllInvitations(t, admin, workspace.Id), 1)
		assert.Contains(t, logs.getText(), "email=r***@example.com")
		assert.Contains(t, logs.getText(), "the test mail server refuses the message")
		assert.NotContains(t, logs.getText(), response.JSON201.Token)
	})
}
