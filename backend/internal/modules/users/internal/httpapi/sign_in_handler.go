package httpapi

import (
	"context"
	"fmt"

	"databasus-backend/internal/modules/users/internal/signin"
)

func (h *Handler) SignIn(ctx context.Context, request SignInRequestObject) (SignInResponseObject, error) {
	outcome, err := h.signIn.SignIn(ctx, signin.SignInRequest{
		Email:           request.Body.Email,
		Password:        getSecret(request.Body.Password),
		TurnstileAnswer: request.Body.CloudflareTurnstileToken,
	})
	if err != nil {
		return nil, err
	}

	body, err := toSignInOutcomeBody(outcome)
	if err != nil {
		return nil, err
	}

	var headers SignIn200ResponseHeaders

	if outcome.Session != nil {
		sessionCookie := newSessionCookie(ctx, outcome.Session.Token)
		headers.SetCookie = &sessionCookie
	}

	return SignIn200JSONResponse{Body: body, Headers: headers}, nil
}

func (h *Handler) GetSignInOptions(
	ctx context.Context,
	_ GetSignInOptionsRequestObject,
) (GetSignInOptionsResponseObject, error) {
	options, err := h.signIn.GetSignInOptions(ctx)
	if err != nil {
		return nil, err
	}

	return GetSignInOptions200JSONResponse{
		HasAnyUser:         options.HasAnyUser,
		InstallationType:   options.InstallationType,
		IsRegistrationOpen: options.IsRegistrationOpen,
	}, nil
}

func toSignInOutcomeBody(outcome signin.SignInOutcome) (SignInOutcome, error) {
	var body SignInOutcome

	if outcome.PendingSignIn != nil {
		return toPendingSignInOutcomeBody(*outcome.PendingSignIn)
	}

	err := body.FromSignInCompleted(SignInCompleted{
		Outcome: SignInCompletedOutcomeCOMPLETED,
		UserId:  outcome.Session.UserID,
	})

	return body, err
}

func toPendingSignInOutcomeBody(pendingSignIn signin.PendingSignInView) (SignInOutcome, error) {
	var body SignInOutcome

	switch pendingSignIn.Kind {
	case signin.PendingSignInKindEmailCode:
		err := body.FromSignInCodeRequired(SignInCodeRequired{
			Outcome:         SignInCodeRequiredOutcomeCODEREQUIRED,
			PendingSignInId: pendingSignIn.PendingSignInID,
			Email:           pendingSignIn.Email,
		})

		return body, err
	case signin.PendingSignInKindAuthenticatorCode:
		err := body.FromSignInAuthenticatorCodeRequired(SignInAuthenticatorCodeRequired{
			Outcome:         SignInAuthenticatorCodeRequiredOutcomeAUTHENTICATORCODEREQUIRED,
			PendingSignInId: pendingSignIn.PendingSignInID,
		})

		return body, err
	case signin.PendingSignInKindAuthenticatorSetup:
		if pendingSignIn.Setup == nil {
			return body, errSetupMissing
		}

		err := body.FromSignInAuthenticatorSetupRequired(SignInAuthenticatorSetupRequired{
			Outcome:         SignInAuthenticatorSetupRequiredOutcomeAUTHENTICATORSETUPREQUIRED,
			PendingSignInId: pendingSignIn.PendingSignInID,
			Secret:          pendingSignIn.Setup.Secret,
			OtpauthUri:      pendingSignIn.Setup.Address,
			ExpiresAt:       pendingSignIn.Setup.ExpiresAt,
		})

		return body, err
	}

	return body, fmt.Errorf("unknown pending sign-in kind %q", pendingSignIn.Kind)
}

func (h *Handler) ConfirmSignInAuthenticatorAppSetup(
	ctx context.Context,
	request ConfirmSignInAuthenticatorAppSetupRequestObject,
) (ConfirmSignInAuthenticatorAppSetupResponseObject, error) {
	setupSignIn, err := h.signIn.ConfirmSignInAuthenticatorAppSetup(
		ctx, request.PendingSignInId, getSecret(request.Body.Code), request.Body.CloudflareTurnstileToken,
	)
	if err != nil {
		return nil, err
	}

	return ConfirmSignInAuthenticatorAppSetup200JSONResponse{
		Body: AuthenticatorAppSetupSession{
			UserId:        setupSignIn.Session.UserID,
			RecoveryCodes: setupSignIn.RecoveryCodes,
		},
		Headers: ConfirmSignInAuthenticatorAppSetup200ResponseHeaders{
			SetCookie: newSessionCookie(ctx, setupSignIn.Session.Token),
		},
	}, nil
}

func (h *Handler) VerifySignInCode(
	ctx context.Context,
	request VerifySignInCodeRequestObject,
) (VerifySignInCodeResponseObject, error) {
	session, err := h.signIn.VerifySignInCode(
		ctx, request.PendingSignInId, getSecret(request.Body.Code), request.Body.CloudflareTurnstileToken,
	)
	if err != nil {
		return nil, err
	}

	return VerifySignInCode200JSONResponse{
		Body:    SignedInUser{UserId: session.UserID},
		Headers: VerifySignInCode200ResponseHeaders{SetCookie: newSessionCookie(ctx, session.Token)},
	}, nil
}

func (h *Handler) ResendSignInCode(
	ctx context.Context,
	request ResendSignInCodeRequestObject,
) (ResendSignInCodeResponseObject, error) {
	pendingSignIn, err := h.signIn.ResendSignInCode(ctx, request.PendingSignInId, request.Body.CloudflareTurnstileToken)
	if err != nil {
		return nil, err
	}

	return ResendSignInCode200JSONResponse{
		PendingSignInId: pendingSignIn.PendingSignInID,
		Email:           pendingSignIn.Email,
	}, nil
}

func (h *Handler) SignInWithGitHub(
	ctx context.Context,
	request SignInWithGitHubRequestObject,
) (SignInWithGitHubResponseObject, error) {
	session, err := h.signIn.SignInWithGitHub(ctx, toOAuthSignInRequest(*request.Body))
	if err != nil {
		return nil, err
	}

	return SignInWithGitHub200JSONResponse{
		Body:    SignedInUser{UserId: session.UserID},
		Headers: SignInWithGitHub200ResponseHeaders{SetCookie: newSessionCookie(ctx, session.Token)},
	}, nil
}

func (h *Handler) SignInWithGoogle(
	ctx context.Context,
	request SignInWithGoogleRequestObject,
) (SignInWithGoogleResponseObject, error) {
	session, err := h.signIn.SignInWithGoogle(ctx, toOAuthSignInRequest(*request.Body))
	if err != nil {
		return nil, err
	}

	return SignInWithGoogle200JSONResponse{
		Body:    SignedInUser{UserId: session.UserID},
		Headers: SignInWithGoogle200ResponseHeaders{SetCookie: newSessionCookie(ctx, session.Token)},
	}, nil
}

func toOAuthSignInRequest(body OAuthSignInRequest) signin.OAuthSignInRequest {
	return signin.OAuthSignInRequest{Code: body.Code, RedirectURI: body.RedirectUri}
}
