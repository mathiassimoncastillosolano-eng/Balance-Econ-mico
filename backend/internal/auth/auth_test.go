package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secret = "0123456789abcdef0123456789abcdef"

func TestPasswordHash(t *testing.T) {
	h, err := HashPassword("Demo2026")
	if err != nil || !CheckPassword(h, "Demo2026") || CheckPassword(h, "demo2026") {
		t.Fatal("hash/verify falló")
	}
}

func TestTokenLifecycle(t *testing.T) {
	m := NewManager(secret, "iss")
	tok, err := m.Issue("user-1", 3, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	c, err := m.Parse(tok)
	if err != nil || c.Subject != "user-1" || c.TokenVersion != 3 {
		t.Fatalf("parse: %v %+v", err, c)
	}
	if _, err := m.Parse(tok + "x"); err == nil {
		t.Error("token alterado aceptado")
	}
	if _, err := NewManager("otro-secreto-otro-secreto-otro-00", "iss").Parse(tok); err == nil {
		t.Error("firma de otro secreto aceptada")
	}
	if _, err := NewManager(secret, "otro-iss").Parse(tok); err == nil {
		t.Error("issuer distinto aceptado")
	}
	expired, _ := m.Issue("u", 0, -time.Minute)
	if _, err := m.Parse(expired); err == nil {
		t.Error("token expirado aceptado")
	}
}

func TestRejectsAlgNone(t *testing.T) {
	none := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{Subject: "x", Issuer: "iss", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))})
	s, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := NewManager(secret, "iss").Parse(s); err == nil {
		t.Fatal("alg=none aceptado")
	}
}

func TestResetCode(t *testing.T) {
	m := NewManager(secret, "iss")
	code, err := NewResetCode()
	if err != nil || len(code) != 6 || strings.Trim(code, "0123456789") != "" {
		t.Fatalf("código inválido: %q %v", code, err)
	}
	h := m.HashCode("u1", code)
	if !m.CodeMatches("u1", code, h) || m.CodeMatches("u2", code, h) || m.CodeMatches("u1", "000000x", h) {
		t.Error("verificación de código incorrecta")
	}
}
