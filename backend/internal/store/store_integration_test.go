package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/moniq/api/internal/domain"
)

// Se ejecuta solo con MONIQ_TEST_DATABASE_URL (BD de PRUEBAS con 001_schema.sql aplicado).
func TestIntegrationCRUDAndIsolation(t *testing.T) {
	url := os.Getenv("MONIQ_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("MONIQ_TEST_DATABASE_URL no definida")
	}
	ctx := context.Background()
	pool, err := Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	st := New(pool, time.UTC)

	suffix := time.Now().Format("150405.000000")
	a, err := st.CreateUser(ctx, "Ana Test", "ana"+suffix+"@test.pe", "hash", false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := st.CreateUser(ctx, "Beto Test", "beto"+suffix+"@test.pe", "hash", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from public.users where id in ($1::uuid,$2::uuid)`, a.ID, b.ID)
	})

	// Starter: 7 categorías y sin movimientos.
	d, _ := st.LoadData(ctx, a.ID)
	if len(d.Categories) != 7 || len(d.Transactions) != 0 {
		t.Fatalf("starter inesperado: %d cats, %d tx", len(d.Categories), len(d.Transactions))
	}

	// Duplicado de nombre (insensible a mayúsculas/espacios) → conflicto.
	cat, err := st.CreateCategory(ctx, a.ID, domain.CategoryInput{Name: "Mascotas", Type: "EGRESO", Color: "#112233", Icon: "heart", Status: "ACTIVO"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateCategory(ctx, a.ID, domain.CategoryInput{Name: "  mascotas ", Type: "EGRESO", Color: "#112233", Icon: "heart", Status: "ACTIVO"}); err == nil {
		t.Error("se permitió categoría duplicada")
	}
	con, err := st.CreateConcept(ctx, a.ID, domain.ConceptInput{CategoryID: cat.ID, Name: "Veterinario", BaseAmount: 80, Status: "ACTIVO"})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := st.CreateTransaction(ctx, a.ID, domain.TransactionInput{ConceptID: con.ID, Amount: 80.5, Date: "2026-01-10", Note: "vacuna"})
	if err != nil || tx.Amount != 80.5 {
		t.Fatalf("crear movimiento: %v %+v", err, tx)
	}
	if _, err := st.CreateBudget(ctx, a.ID, cat.ID, 300); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateBudget(ctx, a.ID, cat.ID, 300); err == nil {
		t.Error("se permitió presupuesto duplicado")
	}
	// No se puede cambiar el tipo con conceptos vigentes.
	inc := "INGRESO"
	if _, err := st.UpdateCategory(ctx, a.ID, cat.ID, domain.CategoryPatch{Type: &inc}); err == nil {
		t.Error("se permitió cambiar el tipo con conceptos")
	}

	// Aislamiento: B no ve ni toca datos de A.
	if err := st.RemoveTransaction(ctx, b.ID, tx.ID); err == nil {
		t.Error("B eliminó un movimiento de A")
	}
	if _, err := st.UpdateCategory(ctx, b.ID, cat.ID, domain.CategoryPatch{Name: ptr("hack")}); err == nil {
		t.Error("B editó una categoría de A")
	}
	if _, err := st.CreateTransaction(ctx, b.ID, domain.TransactionInput{ConceptID: con.ID, Amount: 1, Date: "2026-01-10"}); err == nil {
		t.Error("B creó un movimiento con un concepto de A")
	}

	// Eliminar/restaurar movimiento.
	if err := st.RemoveTransaction(ctx, a.ID, tx.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.RestoreTransaction(ctx, a.ID, tx.ID); err != nil {
		t.Fatal(err)
	}

	// Eliminar categoría archivando: archiva concepto y presupuesto.
	if err := st.DeleteCategory(ctx, a.ID, cat.ID, domain.DeleteCategoryInput{Strategy: "archive"}); err != nil {
		t.Fatal(err)
	}
	d, _ = st.LoadData(ctx, a.ID)
	for _, bd := range d.Budgets {
		if bd.CategoryID == cat.ID && bd.DeletedAt == nil {
			t.Error("presupuesto sin archivar")
		}
	}

	// Demo: 12 meses de datos.
	demo, err := st.CreateUser(ctx, "Demo Test", "demo"+suffix+"@test.pe", "hash", true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `delete from public.users where id=$1::uuid`, demo.ID) })
	dd, _ := st.LoadData(ctx, demo.ID)
	if len(dd.Categories) != 11 || len(dd.Transactions) < 200 || len(dd.Budgets) != 7 {
		t.Errorf("demo inesperado: %d cats, %d tx, %d budgets", len(dd.Categories), len(dd.Transactions), len(dd.Budgets))
	}
}

func ptr[T any](v T) *T { return &v }
