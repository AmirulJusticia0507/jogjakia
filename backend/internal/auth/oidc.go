package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

var ErrInvalidAssertion = errors.New("invalid OIDC assertion")

type OIDCVerifier struct {
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
	clientID string
}

type Identity struct {
	Subject string `json:"sub"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	NIP     string `json:"nip"`
}

func NewOIDCVerifier(ctx context.Context, issuer, clientID string) (*OIDCVerifier, error) {
	issuer = strings.TrimRight(issuer, "/")
	if issuer == "" || clientID == "" {
		return nil, errors.New("SSO issuer and client ID are required")
	}
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("discover OIDC issuer: %w", err)
	}
	return &OIDCVerifier{
		provider: provider,
		verifier: provider.Verifier(&oidc.Config{SkipClientIDCheck: true}),
		clientID: clientID,
	}, nil
}

func (v *OIDCVerifier) User(ctx context.Context, accessToken string) (Identity, error) {
	var empty Identity
	if accessToken == "" || len(accessToken) > 16*1024 || strings.ContainsAny(accessToken, " \t\r\n") {
		return empty, ErrInvalidAssertion
	}
	idToken, err := v.verifier.Verify(ctx, accessToken)
	if err != nil {
		return empty, ErrInvalidAssertion
	}
	var tokenClaims struct {
		Subject         string   `json:"sub"`
		Audience        []string `json:"aud"`
		AuthorizedParty string   `json:"azp"`
	}
	if err := idToken.Claims(&tokenClaims); err != nil || tokenClaims.Subject == "" {
		return empty, ErrInvalidAssertion
	}
	audienceMatches := tokenClaims.AuthorizedParty == v.clientID
	for _, audience := range tokenClaims.Audience {
		if audience == v.clientID {
			audienceMatches = true
			break
		}
	}
	if !audienceMatches {
		return empty, ErrInvalidAssertion
	}

	userInfo, err := v.provider.UserInfo(ctx, oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken}))
	if err != nil || userInfo.Subject != tokenClaims.Subject {
		return empty, ErrInvalidAssertion
	}
	identity := Identity{Subject: userInfo.Subject}
	if err := userInfo.Claims(&identity); err != nil {
		return empty, ErrInvalidAssertion
	}
	if identity.Subject != userInfo.Subject {
		return empty, ErrInvalidAssertion
	}
	return identity, nil
}
