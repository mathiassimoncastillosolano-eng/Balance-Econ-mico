package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTokenInfoVerifier(t *testing.T) {
	body := `{"iss":"https://accounts.google.com","aud":"cid.apps.googleusercontent.com","sub":"123","email":"Ana@Mail.com","email_verified":"true","name":"Ana Ruiz","picture":"https://x/y.png"}`
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	v := &TokenInfoVerifier{ClientID: "cid.apps.googleusercontent.com", Endpoint: srv.URL, Client: srv.Client()}
	tok := "aaa.bbb.ccc"

	id, err := v.Verify(context.Background(), tok)
	if err != nil || id.Sub != "123" || id.Email != "ana@mail.com" {
		t.Fatalf("esperaba identidad válida, obtuve %+v %v", id, err)
	}
	v.ClientID = "otro"
	if _, err := v.Verify(context.Background(), tok); err != ErrGoogleToken {
		t.Fatalf("audiencia distinta debe rechazarse: %v", err)
	}
	v.ClientID = "cid.apps.googleusercontent.com"
	status, body = http.StatusBadRequest, `{"error":"invalid_token"}`
	if _, err := v.Verify(context.Background(), tok); err != ErrGoogleToken {
		t.Fatalf("400 de Google debe rechazarse: %v", err)
	}
	status, body = http.StatusOK, `{"iss":"https://accounts.google.com","aud":"cid.apps.googleusercontent.com","sub":"1","email":"a@b.co","email_verified":"false"}`
	if _, err := v.Verify(context.Background(), tok); err != ErrGoogleToken {
		t.Fatalf("correo sin verificar debe rechazarse: %v", err)
	}
	if _, err := v.Verify(context.Background(), "malformado"); err != ErrGoogleToken {
		t.Fatalf("formato inválido debe rechazarse: %v", err)
	}
}
