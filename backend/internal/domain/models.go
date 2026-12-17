// Package domain define las entidades de MONIQ y sus validaciones puras (sin I/O).
// El JSON coincide con src/types/domain.ts del frontend.
package domain

import "time"

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

type Category struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Type      string     `json:"type"`
	Color     string     `json:"color"`
	Icon      string     `json:"icon"`
	Status    string     `json:"status"`
	DeletedAt *time.Time `json:"deletedAt"`
}

type Concept struct {
	ID         string     `json:"id"`
	CategoryID string     `json:"categoryId"`
	Name       string     `json:"name"`
	BaseAmount float64    `json:"baseAmount"`
	Status     string     `json:"status"`
	DeletedAt  *time.Time `json:"deletedAt"`
}

type Transaction struct {
	ID        string     `json:"id"`
	ConceptID string     `json:"conceptId"`
	Amount    float64    `json:"amount"`
	Date      string     `json:"date"`
	Note      string     `json:"note"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"deletedAt"`
}

type Budget struct {
	ID         string     `json:"id"`
	CategoryID string     `json:"categoryId"`
	Limit      float64    `json:"limit"`
	DeletedAt  *time.Time `json:"deletedAt"`
}

type Settings struct {
	Theme            string `json:"theme"`
	Accent           string `json:"accent"`
	Currency         string `json:"currency"`
	CompactNumbers   bool   `json:"compactNumbers"`
	DefaultPeriod    string `json:"defaultPeriod"`
	SidebarCollapsed bool   `json:"sidebarCollapsed"`
}

func DefaultSettings() Settings {
	return Settings{Theme: "light", Accent: "azul", Currency: "PEN", DefaultPeriod: "month"}
}

type UserData struct {
	Categories   []Category    `json:"categories"`
	Concepts     []Concept     `json:"concepts"`
	Transactions []Transaction `json:"transactions"`
	Budgets      []Budget      `json:"budgets"`
}

// Entradas de escritura (los punteros indican campos opcionales en PATCH).

type CategoryInput struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Color  string `json:"color"`
	Icon   string `json:"icon"`
	Status string `json:"status"`
}

type CategoryPatch struct {
	Name   *string `json:"name"`
	Type   *string `json:"type"`
	Color  *string `json:"color"`
	Icon   *string `json:"icon"`
	Status *string `json:"status"`
}

type ConceptInput struct {
	CategoryID string  `json:"categoryId"`
	Name       string  `json:"name"`
	BaseAmount float64 `json:"baseAmount"`
	Status     string  `json:"status"`
}

type ConceptPatch struct {
	CategoryID *string  `json:"categoryId"`
	Name       *string  `json:"name"`
	BaseAmount *float64 `json:"baseAmount"`
	Status     *string  `json:"status"`
}

type TransactionInput struct {
	ConceptID string  `json:"conceptId"`
	Amount    float64 `json:"amount"`
	Date      string  `json:"date"`
	Note      string  `json:"note"`
}

type DeleteCategoryInput struct {
	Strategy string `json:"strategy"` // archive | reassign
	TargetID string `json:"targetId"`
}
