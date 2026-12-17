package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/moniq/api/internal/auth"
	"github.com/moniq/api/internal/config"
	"github.com/moniq/api/internal/mailer"
)

// Servidor sin BD: solo ejercita rutas que se resuelven antes de tocar el store.
func testServer(t *testing.T) http.Handler { return testServerRL(t, 1000) }

func testServerRL(t *testing.T, authRL int) http.Handler {
	t.Helper()
	cfg := config.Config{AppEnv: "development", CORSOrigins: []string{"http://localhost:5173"},
		JWTSecret: "0123456789abcdef0123456789abcdef", JWTIssuer: "iss", JWTTTL: time.Hour,
		RateLimitPerMin: 1000, AuthRatePerMin: authRL, Timezone: time.UTC}
	return New(cfg, nil, auth.NewManager(cfg.JWTSecret, cfg.JWTIssuer), mailer.New("", "", "", "", "")).Routes()
}

func do(h http.Handler, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestHealthz(t *testing.T) {
	if w := do(testServer(t), "GET", "/healthz", "", nil); w.Code != 200 {
		t.Fatalf("healthz = %d", w.Code)
	}
}

func TestProtectedRoutesRequireAuth(t *testing.T) {
	h := testServer(t)
	for _, p := range []string{"/api/v1/data", "/api/v1/auth/me", "/api/v1/settings", "/api/v1/data/export"} {
		if w := do(h, "GET", p, "", nil); w.Code != 401 {
			t.Errorf("%s sin token = %d, want 401", p, w.Code)
		}
	}
	if w := do(h, "GET", "/api/v1/data", "", map[string]string{"Authorization": "Bearer basura"}); w.Code != 401 {
		t.Errorf("token basura = %d", w.Code)
	}
	am := auth.NewManager("0123456789abcdef0123456789abcdef", "iss")
	expired, _ := am.Issue("u", 0, -time.Minute)
	if w := do(h, "GET", "/api/v1/data", "", map[string]string{"Authorization": "Bearer " + expired}); w.Code != 401 {
		t.Errorf("token expirado = %d", w.Code)
	}
}

func TestRegisterValidation(t *testing.T) {
	h := testServer(t)
	cases := []struct{ body, field string }{
		{`{"name":"A","email":"a@b.pe","password":"Demo2026"}`, "name"},
		{`{"name":"Ana","email":"mal","password":"Demo2026"}`, "email"},
		{`{"name":"Ana","email":"a@b.pe","password":"corta1"}`, "password"},
	}
	for _, c := range cases {
		w := do(h, "POST", "/api/v1/auth/register", c.body, nil)
		if w.Code != 422 || !strings.Contains(w.Body.String(), `"field":"`+c.field+`"`) {
			t.Errorf("%s → %d %s", c.body, w.Code, w.Body.String())
		}
	}
	if w := do(h, "POST", "/api/v1/auth/register", `{"name":"Ana","extra":1}`, nil); w.Code != 400 {
		t.Errorf("campo desconocido = %d, want 400", w.Code)
	}
	if w := do(h, "POST", "/api/v1/auth/register", `no-json`, nil); w.Code != 400 {
		t.Errorf("json inválido = %d", w.Code)
	}
}

func TestAuthRateLimit(t *testing.T) {
	h := testServerRL(t, 3)
	var last int
	for i := 0; i < 5; i++ {
		last = do(h, "POST", "/api/v1/auth/register", `{}`, nil).Code
	}
	if last != 429 {
		t.Fatalf("tras exceder el límite = %d, want 429", last)
	}
}

func TestCORS(t *testing.T) {
	h := testServer(t)
	w := do(h, "OPTIONS", "/api/v1/data", "", map[string]string{"Origin": "http://localhost:5173"})
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Errorf("origen permitido: %d %v", w.Code, w.Header())
	}
	w = do(h, "OPTIONS", "/api/v1/data", "", map[string]string{"Origin": "https://evil.example"})
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("origen no permitido recibió cabecera CORS")
	}
}

func TestNotFoundJSON(t *testing.T) {
	w := do(testServer(t), "GET", "/nope", "", nil)
	if w.Code != 404 || !strings.Contains(w.Body.String(), `"error"`) {
		t.Errorf("404 = %d %s", w.Code, w.Body.String())
	}
}
