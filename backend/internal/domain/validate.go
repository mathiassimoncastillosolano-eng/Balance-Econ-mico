package domain

import (
	"math"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/moniq/api/internal/httpx"
)

const (
	TypeIngreso = "INGRESO"
	TypeEgreso  = "EGRESO"
)

var (
	colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	iconRe  = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)
	dateRe  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

func NormalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func ValidEmail(e string) bool {
	e = NormalizeEmail(e)
	if len(e) < 5 || len(e) > 254 || strings.ContainsAny(e, " <>") {
		return false
	}
	a, err := mail.ParseAddress(e)
	return err == nil && a.Address == e && strings.Contains(e[strings.LastIndex(e, "@"):], ".")
}

// ValidateEmail devuelve un AppError (field=email) si el correo no es válido.
func ValidateEmail(e string) error {
	if !ValidEmail(e) {
		return httpx.Invalid("Ingresa un correo válido.", "email")
	}
	return nil
}

func ValidateName(name, field string) error {
	n := utf8.RuneCountInString(strings.TrimSpace(name))
	if n < 2 || n > 60 {
		return httpx.Invalid("El nombre debe tener entre 2 y 60 caracteres.", field)
	}
	return nil
}

const PasswordRules = "Mínimo 8 caracteres, con al menos una letra y un número, sin espacios."

func ValidatePassword(p, field string) error {
	hasLetter, hasDigit := false, false
	for _, r := range p {
		switch {
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			return httpx.Invalid(PasswordRules, field)
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r > 127 && strings.ContainsRune("áéíóúüñÁÉÍÓÚÜÑ", r)):
			hasLetter = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
	}
	if len(p) < 8 || len(p) > 72 || !hasLetter || !hasDigit { // 72 = límite de bcrypt
		return httpx.Invalid(PasswordRules, field)
	}
	return nil
}

func validType(t string) bool   { return t == TypeIngreso || t == TypeEgreso }
func validStatus(s string) bool { return s == "ACTIVO" || s == "INACTIVO" }

func ValidateMovementName(name, field string, max int) error {
	n := utf8.RuneCountInString(strings.TrimSpace(name))
	if n == 0 {
		return httpx.Invalid("El nombre no puede estar vacío.", field)
	}
	if n > max {
		return httpx.Invalid("El nombre es demasiado largo.", field)
	}
	return nil
}

func ValidateCategoryInput(in CategoryInput) error {
	if err := ValidateMovementName(in.Name, "name", 60); err != nil {
		return err
	}
	if !validType(in.Type) {
		return httpx.Invalid("El tipo debe ser INGRESO o EGRESO.", "type")
	}
	return validateCategoryLook(in.Color, in.Icon, in.Status)
}

func validateCategoryLook(color, icon, status string) error {
	if !colorRe.MatchString(color) {
		return httpx.Invalid("El color debe tener formato #RRGGBB.", "color")
	}
	if !iconRe.MatchString(icon) {
		return httpx.Invalid("El icono no es válido.", "icon")
	}
	if !validStatus(status) {
		return httpx.Invalid("El estado debe ser ACTIVO o INACTIVO.", "status")
	}
	return nil
}

func ValidateCategoryPatch(p CategoryPatch) error {
	if p.Name != nil {
		if err := ValidateMovementName(*p.Name, "name", 60); err != nil {
			return err
		}
	}
	if p.Type != nil && !validType(*p.Type) {
		return httpx.Invalid("El tipo debe ser INGRESO o EGRESO.", "type")
	}
	if p.Color != nil && !colorRe.MatchString(*p.Color) {
		return httpx.Invalid("El color debe tener formato #RRGGBB.", "color")
	}
	if p.Icon != nil && !iconRe.MatchString(*p.Icon) {
		return httpx.Invalid("El icono no es válido.", "icon")
	}
	if p.Status != nil && !validStatus(*p.Status) {
		return httpx.Invalid("El estado debe ser ACTIVO o INACTIVO.", "status")
	}
	return nil
}

// Money comprueba que el importe sea finito, no exceda el rango y tenga ≤ 2 decimales.
func ValidMoney(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v < 1e12 && math.Abs(math.Round(v*100)/100-v) < 1e-9
}

func ValidateConceptInput(in ConceptInput) error {
	if !IsUUID(in.CategoryID) {
		return httpx.Invalid("Selecciona una categoría válida.", "categoryId")
	}
	if err := ValidateMovementName(in.Name, "name", 80); err != nil {
		return err
	}
	if in.BaseAmount < 0 || !ValidMoney(in.BaseAmount) {
		return httpx.Invalid("El importe habitual no es válido.", "baseAmount")
	}
	if !validStatus(in.Status) {
		return httpx.Invalid("El estado debe ser ACTIVO o INACTIVO.", "status")
	}
	return nil
}

func ValidateConceptPatch(p ConceptPatch) error {
	if p.CategoryID != nil && !IsUUID(*p.CategoryID) {
		return httpx.Invalid("Selecciona una categoría válida.", "categoryId")
	}
	if p.Name != nil {
		if err := ValidateMovementName(*p.Name, "name", 80); err != nil {
			return err
		}
	}
	if p.BaseAmount != nil && (*p.BaseAmount < 0 || !ValidMoney(*p.BaseAmount)) {
		return httpx.Invalid("El importe habitual no es válido.", "baseAmount")
	}
	if p.Status != nil && !validStatus(*p.Status) {
		return httpx.Invalid("El estado debe ser ACTIVO o INACTIVO.", "status")
	}
	return nil
}

// ValidateTransactionInput valida importes y fecha. `today` es yyyy-MM-dd en la zona horaria de negocio.
func ValidateTransactionInput(in TransactionInput, today string) error {
	if !IsUUID(in.ConceptID) {
		return httpx.Invalid("Selecciona un concepto válido.", "conceptId")
	}
	if math.IsNaN(in.Amount) || math.IsInf(in.Amount, 0) || !(in.Amount > 0) {
		return httpx.Invalid("El importe debe ser mayor a 0.", "amount")
	}
	if !ValidMoney(in.Amount) {
		return httpx.Invalid("El importe admite máximo 2 decimales (y un valor razonable).", "amount")
	}
	if !dateRe.MatchString(in.Date) {
		return httpx.Invalid("La fecha no es válida.", "date")
	}
	if _, err := time.Parse("2006-01-02", in.Date); err != nil {
		return httpx.Invalid("La fecha no es válida.", "date")
	}
	if in.Date > today {
		return httpx.Invalid("La fecha no puede ser futura.", "date")
	}
	if utf8.RuneCountInString(in.Note) > 500 {
		return httpx.Invalid("La nota admite máximo 500 caracteres.", "note")
	}
	return nil
}

func ValidateBudgetLimit(limit float64) error {
	if math.IsNaN(limit) || !(limit > 0) || !ValidMoney(limit) {
		return httpx.Invalid("El límite debe ser mayor a 0 y admite máximo 2 decimales.", "limit")
	}
	return nil
}

func ValidateSettings(s Settings) error {
	switch s.Theme {
	case "light", "dark", "system":
	default:
		return httpx.Invalid("Tema no válido.", "theme")
	}
	switch s.Accent {
	case "azul", "bosque", "violeta", "cobre":
	default:
		return httpx.Invalid("Color de acento no válido.", "accent")
	}
	switch s.Currency {
	case "PEN", "USD", "EUR":
	default:
		return httpx.Invalid("Moneda no válida.", "currency")
	}
	switch s.DefaultPeriod {
	case "month", "quarter", "semester", "year":
	default:
		return httpx.Invalid("Periodo no válido.", "defaultPeriod")
	}
	return nil
}

func IsUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil && len(s) == 36
}

// TodayIn devuelve la fecha de hoy (yyyy-MM-dd) en la zona horaria indicada.
func TodayIn(loc *time.Location, now time.Time) string { return now.In(loc).Format("2006-01-02") }
