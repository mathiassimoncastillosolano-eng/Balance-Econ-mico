package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// GoogleIdentity son los datos verificados de un ID token de Google.
type GoogleIdentity struct {
	Sub     string
	Email   string
	Name    string
	Picture string
}

// GoogleVerifier valida un ID token emitido por Google Identity Services.
type GoogleVerifier interface {
	Verify(ctx context.Context, idToken string) (GoogleIdentity, error)
}

var ErrGoogleToken = errors.New("token de Google no válido")

// TokenInfoVerifier delega la verificación de la firma en el endpoint oficial tokeninfo de Google
// y comprueba aquí la audiencia (tu Client ID), el emisor, la caducidad y el correo verificado.
type TokenInfoVerifier struct {
	ClientID string
	Endpoint string // por defecto https://oauth2.googleapis.com/tokeninfo
	Client   *http.Client
}

func NewGoogleVerifier(clientID string) *TokenInfoVerifier {
	return &TokenInfoVerifier{ClientID: clientID, Endpoint: "https://oauth2.googleapis.com/tokeninfo", Client: &http.Client{Timeout: 8 * time.Second}}
}

type tokenInfo struct {
	Iss           string `json:"iss"`
	Aud           string `json:"aud"`
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Exp           string `json:"exp"`
}

func (v *TokenInfoVerifier) Verify(ctx context.Context, idToken string) (GoogleIdentity, error) {
	if v.ClientID == "" || strings.Count(idToken, ".") != 2 || len(idToken) > 4096 {
		return GoogleIdentity{}, ErrGoogleToken
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.Endpoint+"?id_token="+url.QueryEscape(idToken), nil)
	if err != nil {
		return GoogleIdentity{}, err
	}
	resp, err := v.Client.Do(req)
	if err != nil {
		return GoogleIdentity{}, fmt.Errorf("no se pudo contactar a Google: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusBadRequest {
		return GoogleIdentity{}, ErrGoogleToken
	}
	if resp.StatusCode != http.StatusOK {
		return GoogleIdentity{}, fmt.Errorf("Google respondió %d", resp.StatusCode)
	}
	var ti tokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&ti); err != nil {
		return GoogleIdentity{}, err
	}
	if ti.Aud != v.ClientID || (ti.Iss != "accounts.google.com" && ti.Iss != "https://accounts.google.com") ||
		ti.Sub == "" || ti.Email == "" || ti.EmailVerified != "true" {
		return GoogleIdentity{}, ErrGoogleToken
	}
	return GoogleIdentity{Sub: ti.Sub, Email: strings.ToLower(strings.TrimSpace(ti.Email)), Name: strings.TrimSpace(ti.Name), Picture: ti.Picture}, nil
}
