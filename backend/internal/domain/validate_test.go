package domain

import (
	"errors"
	"testing"

	"github.com/moniq/api/internal/httpx"
)

const goodID = "3f2b8c1e-9a4d-4e7b-8f10-2a6c5d7e9b01"

func field(err error) string {
	var app *httpx.AppError
	if errors.As(err, &app) {
		return app.Field
	}
	return "<nil>"
}

func TestValidatePassword(t *testing.T) {
	cases := map[string]bool{
		"Demo2026": true, "abc12345": true, "contraseña1": true,
		"short1": false, "sinnumeros": false, "12345678": false, "con espacio1": false, "": false,
	}
	for p, ok := range cases {
		if got := ValidatePassword(p, "password") == nil; got != ok {
			t.Errorf("ValidatePassword(%q) = %v, want %v", p, got, ok)
		}
	}
}

func TestValidEmail(t *testing.T) {
	for e, ok := range map[string]bool{"a@b.pe": true, " Demo@EconomicBalance.pe ": true, "x": false, "a@b": false, "a b@c.com": false, "<a@b.com>": false} {
		if ValidEmail(e) != ok {
			t.Errorf("ValidEmail(%q) != %v", e, ok)
		}
	}
	if NormalizeEmail("  A@B.Pe ") != "a@b.pe" {
		t.Error("NormalizeEmail")
	}
}

func TestValidateTransactionInput(t *testing.T) {
	today := "2026-12-17"
	ok := TransactionInput{ConceptID: goodID, Amount: 10.5, Date: "2026-12-17", Note: "x"}
	if err := ValidateTransactionInput(ok, today); err != nil {
		t.Fatalf("válido rechazado: %v", err)
	}
	tests := []struct {
		name  string
		mut   func(*TransactionInput)
		field string
	}{
		{"concepto inválido", func(i *TransactionInput) { i.ConceptID = "x" }, "conceptId"},
		{"importe 0", func(i *TransactionInput) { i.Amount = 0 }, "amount"},
		{"importe negativo", func(i *TransactionInput) { i.Amount = -1 }, "amount"},
		{"3 decimales", func(i *TransactionInput) { i.Amount = 1.234 }, "amount"},
		{"enorme", func(i *TransactionInput) { i.Amount = 1e15 }, "amount"},
		{"fecha futura", func(i *TransactionInput) { i.Date = "2026-12-18" }, "date"},
		{"fecha mal formada", func(i *TransactionInput) { i.Date = "17/12/2026" }, "date"},
		{"fecha imposible", func(i *TransactionInput) { i.Date = "2026-02-30" }, "date"},
		{"nota larga", func(i *TransactionInput) { i.Note = string(make([]rune, 501)) + "é" }, "note"},
	}
	for _, tc := range tests {
		in := ok
		tc.mut(&in)
		if f := field(ValidateTransactionInput(in, today)); f != tc.field {
			t.Errorf("%s: field=%q, want %q", tc.name, f, tc.field)
		}
	}
}

func TestValidMoney(t *testing.T) {
	for v, want := range map[float64]bool{0.1: true, 1234.56: true, 19.99: true, 0.001: false, 1e12: false} {
		if ValidMoney(v) != want {
			t.Errorf("ValidMoney(%v) != %v", v, want)
		}
	}
}

func TestCategoryValidation(t *testing.T) {
	good := CategoryInput{Name: "Comida", Type: "EGRESO", Color: "#19B98A", Icon: "basket", Status: "ACTIVO"}
	if err := ValidateCategoryInput(good); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		mut   func(*CategoryInput)
		field string
	}{
		"nombre vacío": {func(i *CategoryInput) { i.Name = "  " }, "name"},
		"tipo":         {func(i *CategoryInput) { i.Type = "OTRO" }, "type"},
		"color":        {func(i *CategoryInput) { i.Color = "red" }, "color"},
		"icono":        {func(i *CategoryInput) { i.Icon = "<script>" }, "icon"},
		"estado":       {func(i *CategoryInput) { i.Status = "x" }, "status"},
	} {
		in := good
		tc.mut(&in)
		if f := field(ValidateCategoryInput(in)); f != tc.field {
			t.Errorf("%s: field=%q want %q", name, f, tc.field)
		}
	}
}

func TestConceptAndBudgetAndSettings(t *testing.T) {
	if f := field(ValidateConceptInput(ConceptInput{CategoryID: goodID, Name: "A", BaseAmount: -1, Status: "ACTIVO"})); f != "baseAmount" {
		t.Errorf("baseAmount: %q", f)
	}
	if f := field(ValidateBudgetLimit(0)); f != "limit" {
		t.Errorf("limit: %q", f)
	}
	if ValidateBudgetLimit(100.25) != nil {
		t.Error("límite válido rechazado")
	}
	if f := field(ValidateSettings(Settings{Theme: "neon", Accent: "azul", Currency: "PEN", DefaultPeriod: "month"})); f != "theme" {
		t.Errorf("theme: %q", f)
	}
	if ValidateSettings(DefaultSettings()) != nil {
		t.Error("ajustes por defecto inválidos")
	}
}
