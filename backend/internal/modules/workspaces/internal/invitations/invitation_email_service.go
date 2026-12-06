package invitations

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"strings"
)

type invitationEmailRequest struct {
	to            string
	inviterName   string
	workspaceName string
	invitation    Invitation
	token         string
}

// sendInvitationEmail runs after the commit. The log entry of a refused send names the address and
// the reason, so the operator can tell which email did not arrive, but never the token.
func (s *Service) sendInvitationEmail(ctx context.Context, request invitationEmailRequest) EmailDelivery {
	link := strings.TrimRight(s.publicURL, "/") + "/invite#" + request.token
	subject, body := buildInvitationEmail(request, link)

	err := s.mailer.SendEmail(ctx, request.to, subject, body)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to send the invitation email",
			slog.String("invitation_id", request.invitation.ID.String()),
			slog.String("email", request.to),
			slog.Any("error", err))

		return EmailDeliveryFailed
	}

	return EmailDeliverySent
}

func buildInvitationEmail(request invitationEmailRequest, link string) (string, string) {
	expiresAt := request.invitation.ExpiresAt.UTC().Format("2 January 2006, 15:04 UTC")

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px;">
	<div style="background-color: #f8f9fa; border-radius: 8px; padding: 30px; margin: 20px 0;">
		<h1 style="color: #0d6efd; margin-top: 0;">Workspace Invitation</h1>

		<p style="font-size: 16px; margin: 20px 0;">
			<strong>%s</strong> has invited you to join the <strong>%s</strong> workspace as a <strong>%s</strong>.
		</p>

		<p style="margin: 20px 0;">
			<a href="%s" style="display: inline-block; padding: 12px 24px; background-color: #0d6efd; color: white; text-decoration: none; border-radius: 4px;">
				Accept the invitation
			</a>
		</p>

		<p style="font-size: 14px; margin: 20px 0;">
			The link works once and expires on %s. You can sign up with any email address.
		</p>

		<hr style="border: none; border-top: 1px solid #dee2e6; margin: 30px 0;">

		<p style="font-size: 14px; color: #6c757d; margin: 0;">
			This is an automated message from Databasus. If you didn't expect this invitation, you can safely ignore this email.
		</p>
	</div>
</body>
</html>
	`,
		html.EscapeString(request.inviterName),
		html.EscapeString(request.workspaceName),
		html.EscapeString(string(request.invitation.Role)),
		html.EscapeString(link),
		expiresAt,
	)

	return fmt.Sprintf("You've been invited to %s workspace", request.workspaceName), body
}
