package signin

import (
	"context"
	"fmt"
	"strings"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/modules/users/internal/accounts"
	"databasus-backend/internal/modules/users/internal/identity"
)

type SignUpRequest struct {
	Email           string
	Password        string
	Name            string
	TurnstileAnswer *string
	InvitationToken *string
}

// SignUp creates the user and signs them in. Without an invitation token it needs open registration,
// except for the first user, who claims the instance. With a token only the invitation decides: the
// subscribers accept it in the same transaction, and with no subscriber the sign-up fails closed.
func (s *Service) SignUp(ctx context.Context, request SignUpRequest) (Session, error) {
	err := validateSignUp(request)
	if err != nil {
		return Session{}, err
	}

	err = s.turnstile.Verify(ctx, request.TurnstileAnswer)
	if err != nil {
		return Session{}, err
	}

	hashedPassword, err := identity.HashPassword(request.Password)
	if err != nil {
		return Session{}, err
	}

	var signedUpUser accounts.UserRecord

	err = s.transactor.Transaction(ctx, func(ctx context.Context) error {
		_, isFound, err := s.accounts.GetRecordByEmail(ctx, request.Email)
		if err != nil {
			return err
		}

		if isFound {
			return accounts.ErrEmailTaken
		}

		checkOrdinaryUserAllowed := s.checkRegistrationOpen
		if request.InvitationToken != nil {
			checkOrdinaryUserAllowed = s.checkInvitationAcceptable
		}

		signedUpUser, err = s.accounts.CreateUserClaimingEmptyInstance(ctx, accounts.NewUser{
			Email:                    request.Email,
			Name:                     request.Name,
			HashedPassword:           &hashedPassword,
			GitHubOAuthID:            nil,
			GoogleOAuthID:            nil,
			OrdinaryRole:             identity.RoleMember,
			CheckOrdinaryUserAllowed: checkOrdinaryUserAllowed,
		})
		if err != nil {
			return err
		}

		err = s.recordAuditEvent(ctx, signedUpUser, "User registered with email: "+signedUpUser.Email)
		if err != nil {
			return err
		}

		if request.InvitationToken == nil {
			return nil
		}

		return s.publishSigningUpByInvitation(ctx, SigningUpByInvitation{
			User:            signedUpUser.ToUser(),
			InvitationToken: *request.InvitationToken,
		})
	})
	if err != nil {
		return Session{}, err
	}

	return s.issueSession(ctx, signedUpUser)
}

// SubscribeToSigningUpByInvitation adds a handler after the ones subscribed before it. internal/app
// subscribes while it builds the application.
func (s *Service) SubscribeToSigningUpByInvitation(handler SigningUpByInvitationHandler) {
	s.invitationHandlers = append(s.invitationHandlers, handler)
}

func (s *Service) checkInvitationAcceptable(context.Context) error {
	if len(s.invitationHandlers) == 0 {
		return ErrInvitationNotFound
	}

	return nil
}

func (s *Service) publishSigningUpByInvitation(ctx context.Context, event SigningUpByInvitation) error {
	if len(s.invitationHandlers) == 0 {
		return ErrInvitationNotFound
	}

	for _, handler := range s.invitationHandlers {
		err := handler(ctx, event)
		if err != nil {
			return err
		}
	}

	return nil
}

func validateSignUp(request SignUpRequest) error {
	var fieldErrors []apierror.FieldError

	if !identity.IsEmailAddress(request.Email) {
		fieldErrors = append(fieldErrors, apierror.FieldError{Field: "email", Detail: "is not an email address"})
	}

	if !identity.IsPasswordLongEnough(request.Password) {
		fieldErrors = append(fieldErrors, apierror.FieldError{
			Field:  "password",
			Detail: fmt.Sprintf("must be at least %d characters long", identity.MinPasswordLength),
		})
	}

	if strings.TrimSpace(request.Name) == "" {
		fieldErrors = append(fieldErrors, apierror.FieldError{Field: "name", Detail: "is required"})
	}

	if len(fieldErrors) > 0 {
		return apierror.NewInvalidFieldsProblem(fieldErrors)
	}

	return nil
}
