// Package handlers expone la API HTTP v1 de MONIQ.
package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/moniq/api/internal/auth"
	"github.com/moniq/api/internal/config"
	"github.com/moniq/api/internal/domain"
	"github.com/moniq/api/internal/httpx"
	"github.com/moniq/api/internal/mailer"
	"github.com/moniq/api/internal/store"
)

type Server struct {
	cfg    config.Config
	store  *store.Store
	auth   *auth.Manager
	mail   *mailer.Mailer
	global *httpx.Limiter
	authRL *httpx.Limiter
	google auth.GoogleVerifier // nil si GOOGLE_CLIENT_ID no está configurada
	dummy  string              // hash bcrypt falso para igualar tiempos cuando el correo no existe
}

func New(cfg config.Config, st *store.Store, am *auth.Manager, ml *mailer.Mailer) *Server {
	dummy, _ := auth.HashPassword("moniq-dummy-password-1")
	var gv auth.GoogleVerifier
	if cfg.GoogleClientID != "" {
		gv = auth.NewGoogleVerifier(cfg.GoogleClientID)
	}
	return &Server{
		google: gv,
		cfg:    cfg, store: st, auth: am, mail: ml, dummy: dummy,
		global: httpx.NewLimiter(cfg.RateLimitPerMin, time.Minute),
		authRL: httpx.NewLimiter(cfg.AuthRatePerMin, time.Minute),
	}
}

type ctxKey struct{}

func userID(r *http.Request) string { id, _ := r.Context().Value(ctxKey{}).(string); return id }

// requireAuth valida el JWT y que la versión del token siga vigente.
func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "Bearer "
		h := r.Header.Get("Authorization")
		if len(h) <= len(prefix) || h[:len(prefix)] != prefix {
			httpx.Error(w, r, httpx.Unauthorized("Inicia sesión para continuar."))
			return
		}
		claims, err := s.auth.Parse(h[len(prefix):])
		if err != nil {
			httpx.Error(w, r, httpx.Unauthorized("Tu sesión no es válida o ha caducado."))
			return
		}
		acc, err := s.store.AccountByID(r.Context(), claims.Subject)
		if err != nil || acc.TokenVersion != claims.TokenVersion {
			httpx.Error(w, r, httpx.Unauthorized("Tu sesión no es válida o ha caducado."))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, acc.ID)))
	})
}

// idParam extrae y valida el id UUID de la ruta; si no es UUID responde 404.
func idParam(w http.ResponseWriter, r *http.Request, what string) (string, bool) {
	id := chi.URLParam(r, "id")
	if !domain.IsUUID(id) {
		httpx.Error(w, r, httpx.NotFound(what))
		return "", false
	}
	return id, true
}

// Routes construye el router completo.
func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(httpx.Recoverer, httpx.Logger, httpx.SecureHeaders(s.cfg.IsProd()), httpx.CORS(s.cfg.CORSOrigins),
		httpx.RateLimit(s.global, s.cfg.TrustProxy))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { httpx.JSON(w, 200, map[string]string{"status": "ok"}) })
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := s.store.Ping(ctx); err != nil {
			httpx.JSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db_unavailable"})
			return
		}
		httpx.JSON(w, 200, map[string]string{"status": "ready"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Use(httpx.RateLimit(s.authRL, s.cfg.TrustProxy))
			r.Post("/register", s.register)
			r.Post("/login", s.login)
			r.Post("/google", s.googleLogin)
			r.Post("/password/request", s.requestReset)
			r.Post("/password/reset", s.resetPassword)
		})

		r.Group(func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/auth/me", s.me)
			r.Post("/auth/logout", func(w http.ResponseWriter, _ *http.Request) { httpx.NoContent(w) })
			r.Put("/auth/profile", s.updateProfile)
			r.With(httpx.RateLimit(s.authRL, s.cfg.TrustProxy)).Put("/auth/password", s.changePassword)

			r.Get("/data", s.loadData)
			r.Get("/data/export", s.exportData)
			r.Post("/data/reset-demo", s.resetDemo)
			r.Post("/data/clear-movements", s.clearMovements)

			r.Get("/settings", s.getSettings)
			r.Put("/settings", s.putSettings)

			r.Post("/categories", s.createCategory)
			r.Patch("/categories/{id}", s.updateCategory)
			r.Delete("/categories/{id}", s.deleteCategory)

			r.Post("/concepts", s.createConcept)
			r.Patch("/concepts/{id}", s.updateConcept)
			r.Delete("/concepts/{id}", s.deleteConcept)

			r.Post("/transactions", s.createTransaction)
			r.Put("/transactions/{id}", s.updateTransaction)
			r.Delete("/transactions/{id}", s.removeTransaction)
			r.Post("/transactions/{id}/restore", s.restoreTransaction)

			r.Post("/budgets", s.createBudget)
			r.Patch("/budgets/{id}", s.updateBudget)
			r.Delete("/budgets/{id}", s.removeBudget)
		})
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, r, httpx.NotFound("Recurso no encontrado."))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, r, &httpx.AppError{Status: http.StatusMethodNotAllowed, Message: "Método no permitido."})
	})
	return r
}
