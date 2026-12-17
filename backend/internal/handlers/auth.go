package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/moniq/api/internal/auth"
	"github.com/moniq/api/internal/domain"
	"github.com/moniq/api/internal/httpx"
	"github.com/moniq/api/internal/store"
)

type sessionResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

func (s *Server) session(acc store.Account, remember bool) (sessionResponse, error) {
	ttl := s.cfg.JWTTTL
	if remember {
		ttl = s.cfg.JWTRememberTTL
	}
	tok, err := s.auth.Issue(acc.ID, acc.TokenVersion, ttl)
	return sessionResponse{Token: tok, User: acc.User}, err
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Email, Password string }
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	in.Email = domain.NormalizeEmail(in.Email)
	for _, err := range []error{domain.ValidateName(in.Name, "name"), domain.ValidateEmail(in.Email), domain.ValidatePassword(in.Password, "password")} {
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	acc, err := s.store.CreateUser(r.Context(), strings.TrimSpace(in.Name), in.Email, hash, false)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	resp, err := s.session(acc, true)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, resp)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email, Password string
		Remember        bool
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	acc, err := s.store.AccountByEmail(r.Context(), domain.NormalizeEmail(in.Email))
	if store.IsNotFound(err) {
		auth.CheckPassword(s.dummy, in.Password) // iguala el tiempo de respuesta
		httpx.Error(w, r, httpx.Unauthorized("No encontramos una cuenta con ese correo.", "email"))
		return
	}
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if acc.PasswordHash == "" {
		httpx.Error(w, r, httpx.Unauthorized("Esta cuenta entra con Google. Usa el botón «Continuar con Google».", "email"))
		return
	}
	if !auth.CheckPassword(acc.PasswordHash, in.Password) {
		httpx.Error(w, r, httpx.Unauthorized("La contraseña no es correcta.", "password"))
		return
	}
	resp, err := s.session(acc, in.Remember)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	acc, err := s.store.AccountByID(r.Context(), userID(r))
	if err != nil {
		httpx.Error(w, r, httpx.Unauthorized("Tu sesión no es válida o ha caducado."))
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"user": acc.User, "isDemo": acc.IsDemo})
}

func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Email string }
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	in.Email = domain.NormalizeEmail(in.Email)
	for _, err := range []error{domain.ValidateName(in.Name, "name"), domain.ValidateEmail(in.Email)} {
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
	}
	u, err := s.store.UpdateProfile(r.Context(), userID(r), strings.TrimSpace(in.Name), in.Email)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, u)
}

// changePassword devuelve un token nuevo porque la versión anterior queda invalidada.
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var in struct{ Current, Next string }
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	acc, err := s.store.AccountByID(r.Context(), userID(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	// Una cuenta creada con Google no tiene contraseña: puede definir una sin indicar la actual.
	if acc.PasswordHash != "" && !auth.CheckPassword(acc.PasswordHash, in.Current) {
		httpx.Error(w, r, httpx.Invalid("La contraseña actual no es correcta.", "current"))
		return
	}
	if err := domain.ValidatePassword(in.Next, "next"); err != nil {
		httpx.Error(w, r, err)
		return
	}
	hash, err := auth.HashPassword(in.Next)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := s.store.SetPassword(r.Context(), acc.ID, hash); err != nil {
		httpx.Error(w, r, err)
		return
	}
	acc.TokenVersion++
	resp, err := s.session(acc, false)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}

// requestReset genera un código de 6 dígitos. En producción nunca revela si el correo existe ni devuelve el código.
func (s *Server) requestReset(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email string }
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	email := domain.NormalizeEmail(in.Email)
	if err := domain.ValidateEmail(email); err != nil {
		httpx.Error(w, r, err)
		return
	}
	acc, err := s.store.AccountByEmail(r.Context(), email)
	if store.IsNotFound(err) {
		if s.cfg.IsProd() {
			httpx.JSON(w, http.StatusOK, map[string]string{"code": ""})
		} else {
			httpx.Error(w, r, httpx.NotFound("No encontramos una cuenta con ese correo."))
		}
		return
	}
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	code, err := auth.NewResetCode()
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := s.store.CreateReset(r.Context(), acc.ID, s.auth.HashCode(acc.ID, code), s.cfg.ResetCodeTTL); err != nil {
		httpx.Error(w, r, err)
		return
	}
	emailed := false
	if s.mail.Enabled() {
		if err := s.mail.SendResetCode(acc.Email, acc.Name, code, int(s.cfg.ResetCodeTTL/time.Minute)); err != nil {
			slog.Error("no se pudo enviar el correo de recuperación", "err", err)
		} else {
			emailed = true
		}
	} else if s.cfg.IsProd() {
		slog.Warn("SMTP no configurado: el código de recuperación no se puede entregar")
	}
	resp := map[string]any{"code": "", "emailed": emailed}
	if !s.cfg.IsProd() { // el frontend muestra el código en desarrollo
		resp["code"] = code
	}
	httpx.JSON(w, http.StatusOK, resp)
}

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Code, Password string }
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	bad := httpx.Invalid("El código no es válido o ha caducado.", "code")
	acc, err := s.store.AccountByEmail(r.Context(), domain.NormalizeEmail(in.Email))
	if store.IsNotFound(err) {
		httpx.Error(w, r, bad)
		return
	}
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := domain.ValidatePassword(in.Password, "password"); err != nil {
		httpx.Error(w, r, err)
		return
	}
	code := strings.TrimSpace(in.Code)
	if err := s.store.ConsumeReset(r.Context(), acc.ID, func(h string) bool { return s.auth.CodeMatches(acc.ID, code, h) }); err != nil {
		httpx.Error(w, r, err)
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := s.store.SetPassword(r.Context(), acc.ID, hash); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// googleLogin inicia sesión (o crea la cuenta) a partir de un ID token de Google Identity Services.
func (s *Server) googleLogin(w http.ResponseWriter, r *http.Request) {
	if s.google == nil {
		httpx.Error(w, r, httpx.NotFound("El acceso con Google no está habilitado."))
		return
	}
	var in struct {
		Credential string
		Remember   bool
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, r, err)
		return
	}
	id, err := s.google.Verify(r.Context(), in.Credential)
	if err != nil {
		if errors.Is(err, auth.ErrGoogleToken) {
			httpx.Error(w, r, httpx.Unauthorized("No pudimos validar tu cuenta de Google. Inténtalo de nuevo."))
		} else {
			slog.Error("verificación de Google fallida", "err", err)
			httpx.Error(w, r, err)
		}
		return
	}
	acc, err := s.store.GoogleAccount(r.Context(), id.Sub, id.Email, id.Name, id.Picture)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	resp, err := s.session(acc, in.Remember)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}
