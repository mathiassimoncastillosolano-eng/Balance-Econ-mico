// Package config carga y valida la configuración desde variables de entorno.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port        string
	AppEnv      string // development | production
	DatabaseURL string

	JWTSecret       string
	JWTIssuer       string
	JWTTTL          time.Duration // sesión normal
	JWTRememberTTL  time.Duration // "recordarme"
	ResetCodeTTL    time.Duration
	CORSOrigins     []string
	Timezone        *time.Location
	SeedDemo        bool
	TrustProxy      bool
	RateLimitPerMin int // global por IP
	AuthRatePerMin  int // endpoints /auth/* por IP

	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string
	SMTPFrom string

	// GoogleClientID habilita el acceso con Google. Vacío = el endpoint responde 404.
	GoogleClientID string
}

func (c Config) IsProd() bool { return c.AppEnv == "production" }

func get(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func getInt(key string, def int) (int, error) {
	v := get(key, "")
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s debe ser un entero positivo", key)
	}
	return n, nil
}

// Load lee el entorno y devuelve errores agregados si falta algo obligatorio.
func Load() (Config, error) {
	var errs []error
	c := Config{
		Port:           get("PORT", "8080"),
		AppEnv:         strings.ToLower(get("APP_ENV", "development")),
		DatabaseURL:    get("DATABASE_URL", ""),
		JWTSecret:      get("JWT_SECRET", ""),
		JWTIssuer:      get("JWT_ISSUER", "moniq-api"),
		SeedDemo:       strings.EqualFold(get("SEED_DEMO", "false"), "true"),
		TrustProxy:     strings.EqualFold(get("TRUST_PROXY", "false"), "true"),
		SMTPHost:       get("SMTP_HOST", ""),
		SMTPPort:       get("SMTP_PORT", "587"),
		SMTPUser:       get("SMTP_USER", ""),
		SMTPPass:       get("SMTP_PASS", ""),
		SMTPFrom:       get("SMTP_FROM", ""),
		GoogleClientID: get("GOOGLE_CLIENT_ID", ""),
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL es obligatoria"))
	}
	if len(c.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET es obligatoria y debe tener al menos 32 caracteres"))
	}
	if c.AppEnv != "development" && c.AppEnv != "production" {
		errs = append(errs, errors.New("APP_ENV debe ser development o production"))
	}

	ttlH, err := getInt("JWT_TTL_HOURS", 12)
	errs = appendErr(errs, err)
	remD, err := getInt("JWT_REMEMBER_DAYS", 30)
	errs = appendErr(errs, err)
	resetM, err := getInt("RESET_CODE_TTL_MINUTES", 15)
	errs = appendErr(errs, err)
	c.RateLimitPerMin, err = getInt("RATE_LIMIT_PER_MIN", 240)
	errs = appendErr(errs, err)
	c.AuthRatePerMin, err = getInt("AUTH_RATE_LIMIT_PER_MIN", 10)
	errs = appendErr(errs, err)
	c.JWTTTL = time.Duration(ttlH) * time.Hour
	c.JWTRememberTTL = time.Duration(remD) * 24 * time.Hour
	c.ResetCodeTTL = time.Duration(resetM) * time.Minute

	for _, o := range strings.Split(get("CORS_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}

	c.Timezone, err = time.LoadLocation(get("APP_TIMEZONE", "America/Lima"))
	errs = appendErr(errs, err)

	if c.IsProd() && c.SeedDemo {
		errs = append(errs, errors.New("SEED_DEMO no debe activarse en producción"))
	}
	return c, errors.Join(errs...)
}

func appendErr(errs []error, err error) []error {
	if err != nil {
		return append(errs, err)
	}
	return errs
}
