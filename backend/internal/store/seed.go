package store

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type catSeed struct{ key, name, typ, color, icon string }
type conSeed struct {
	key, cat, name string
	base           float64
}

var seedCategories = []catSeed{
	{"cat_sueldo", "Sueldo", "INGRESO", "#19B98A", "briefcase"},
	{"cat_freelance", "Freelance", "INGRESO", "#14B8D4", "laptop"},
	{"cat_inversiones", "Inversiones", "INGRESO", "#6D5DF6", "trending"},
	{"cat_vivienda", "Vivienda", "EGRESO", "#2F6BFF", "home"},
	{"cat_servicios", "Servicios", "EGRESO", "#F5B73B", "zap"},
	{"cat_alimentacion", "Alimentación", "EGRESO", "#F58A3B", "basket"},
	{"cat_transporte", "Transporte", "EGRESO", "#14B8D4", "car"},
	{"cat_salud", "Salud", "EGRESO", "#E0549B", "heart"},
	{"cat_ocio", "Ocio", "EGRESO", "#6D5DF6", "tv"},
	{"cat_educacion", "Educación", "EGRESO", "#0E8C74", "graduation"},
	{"cat_compras", "Compras", "EGRESO", "#F2594F", "shirt"},
}

var seedConcepts = []conSeed{
	{"con_sueldo", "cat_sueldo", "Sueldo mensual", 4800},
	{"con_proyecto", "cat_freelance", "Proyecto web", 1200},
	{"con_asesoria", "cat_freelance", "Asesoría", 450},
	{"con_dividendos", "cat_inversiones", "Dividendos", 210},
	{"con_intereses", "cat_inversiones", "Intereses de ahorro", 65},
	{"con_alquiler", "cat_vivienda", "Alquiler", 1350},
	{"con_mantenimiento", "cat_vivienda", "Mantenimiento", 160},
	{"con_luz", "cat_servicios", "Electricidad", 95},
	{"con_agua", "cat_servicios", "Agua", 48},
	{"con_internet", "cat_servicios", "Internet", 99},
	{"con_telefonia", "cat_servicios", "Telefonía móvil", 55},
	{"con_super", "cat_alimentacion", "Supermercado", 200},
	{"con_restaurantes", "cat_alimentacion", "Restaurantes", 80},
	{"con_delivery", "cat_alimentacion", "Delivery", 40},
	{"con_combustible", "cat_transporte", "Combustible", 140},
	{"con_taxi", "cat_transporte", "Taxi", 28},
	{"con_pasaje", "cat_transporte", "Transporte público", 60},
	{"con_seguro", "cat_salud", "Seguro médico", 190},
	{"con_farmacia", "cat_salud", "Farmacia", 55},
	{"con_streaming", "cat_ocio", "Streaming", 49},
	{"con_salidas", "cat_ocio", "Cine y salidas", 90},
	{"con_gimnasio", "cat_ocio", "Gimnasio", 130},
	{"con_cursos", "cat_educacion", "Cursos online", 120},
	{"con_ropa", "cat_compras", "Ropa", 160},
	{"con_tecnologia", "cat_compras", "Tecnología", 350},
}

var seedBudgets = []struct {
	cat   string
	limit float64
}{
	{"cat_vivienda", 1550}, {"cat_alimentacion", 1200}, {"cat_servicios", 330}, {"cat_transporte", 400},
	{"cat_ocio", 420}, {"cat_salud", 300}, {"cat_compras", 350},
}

// insertCatalog inserta categorías (filtradas por keep, o todas si es nil) y sus conceptos.
// Devuelve el mapa clave→uuid de conceptos.
func insertCatalog(ctx context.Context, tx pgx.Tx, userID string, keep map[string]bool) (cats, cons map[string]string, err error) {
	cats, cons = map[string]string{}, map[string]string{}
	b := &pgx.Batch{}
	for _, c := range seedCategories {
		if keep != nil && !keep[c.key] {
			continue
		}
		id := uuid.NewString()
		cats[c.key] = id
		b.Queue(`insert into public.categories (id, user_id, name, type, color, icon) values ($1::uuid,$2::uuid,$3,$4::public.movement_type,$5,$6)`,
			id, userID, c.name, c.typ, c.color, c.icon)
	}
	for _, c := range seedConcepts {
		catID, ok := cats[c.cat]
		if !ok {
			continue
		}
		id := uuid.NewString()
		cons[c.key] = id
		b.Queue(`insert into public.concepts (id, user_id, category_id, name, base_amount) values ($1::uuid,$2::uuid,$3::uuid,$4,$5::numeric(14,2))`,
			id, userID, catID, c.name, c.base)
	}
	return cats, cons, sendBatch(ctx, tx, b)
}

func sendBatch(ctx context.Context, tx pgx.Tx, b *pgx.Batch) error {
	if b.Len() == 0 {
		return nil
	}
	br := tx.SendBatch(ctx, b)
	for i := 0; i < b.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			_ = br.Close()
			return err
		}
	}
	return br.Close()
}

// seedStarter: catálogo útil sin movimientos para cuentas nuevas.
func seedStarter(ctx context.Context, tx pgx.Tx, userID string) error {
	keep := map[string]bool{}
	for _, k := range []string{"cat_sueldo", "cat_vivienda", "cat_servicios", "cat_alimentacion", "cat_transporte", "cat_salud", "cat_ocio"} {
		keep[k] = true
	}
	_, _, err := insertCatalog(ctx, tx, userID, keep)
	return err
}

// mulberry32: mismo PRNG determinista que el seed del frontend.
func mulberry32(seed int32) func() float64 {
	a := uint32(seed)
	return func() float64 {
		a += 0x6d2b79f5
		t := (a ^ (a >> 15)) * (1 | a)
		t = (t + (t^(t>>7))*(61|t)) ^ t
		return float64(t^(t>>14)) / 4294967296.0
	}
}

// seedDemo: catálogo completo + 12 meses de movimientos + presupuestos.
func seedDemo(ctx context.Context, tx pgx.Tx, userID, todayISO string) error {
	cats, cons, err := insertCatalog(ctx, tx, userID, nil)
	if err != nil {
		return err
	}
	today, _ := time.Parse("2006-01-02", todayISO)
	b := &pgx.Batch{}
	push := func(con string, d time.Time, amount float64, note string) {
		if d.Format("2006-01-02") > todayISO || amount <= 0 {
			return
		}
		b.Queue(`insert into public.transactions (user_id, concept_id, amount, date, note) values ($1::uuid,$2::uuid,$3::numeric(14,2),$4::date,$5)`,
			userID, cons[con], math.Round(amount*100)/100, d.Format("2006-01-02"), note)
	}

	for back := 11; back >= 0; back-- {
		base := time.Date(today.Year(), today.Month()-time.Month(back), 1, 0, 0, 0, 0, time.UTC)
		y, m0 := base.Year(), int(base.Month())-1 // m0: mes 0-based como en JS
		rnd := mulberry32(int32(y*100 + m0 + 7))
		at := func(day int) time.Time { return time.Date(y, time.Month(m0+1), day, 0, 0, 0, 0, time.UTC) }
		vary := func(center, spread float64) float64 { return center * (1 + (rnd()*2-1)*spread) }
		rint := func(lo, hi int) int { return int(math.Floor(float64(lo) + rnd()*float64(hi-lo+1))) }

		push("con_sueldo", at(5), 4800, "Abono de planilla")
		push("con_intereses", at(20), vary(65, 0.12), "")
		if m0 == 2 || m0 == 5 || m0 == 8 || m0 == 11 {
			push("con_dividendos", at(14), vary(210, 0.18), "")
		}
		if rnd() > 0.55 {
			push("con_proyecto", at(rint(9, 24)), vary(1200, 0.35), "Entrega de proyecto")
		}
		for i := 0; i < rint(0, 2); i++ {
			push("con_asesoria", at(rint(3, 27)), vary(450, 0.25), "")
		}

		push("con_alquiler", at(3), 1350, "Alquiler del mes")
		if rnd() > 0.5 {
			push("con_mantenimiento", at(rint(10, 20)), vary(160, 0.2), "")
		}
		push("con_luz", at(rint(8, 12)), vary(95, 0.22), "")
		push("con_agua", at(rint(8, 12)), vary(48, 0.12), "")
		push("con_internet", at(10), 99, "")
		push("con_telefonia", at(11), 55, "")

		for _, day := range []int{4, 11, 18, 25} {
			push("con_super", at(day+rint(0, 2)), vary(200, 0.22), "")
		}
		for i := 0; i < rint(3, 5); i++ {
			push("con_restaurantes", at(rint(2, 28)), vary(80, 0.35), "")
		}
		for i := 0; i < rint(2, 4); i++ {
			push("con_delivery", at(rint(2, 28)), vary(40, 0.3), "")
		}

		push("con_combustible", at(rint(6, 9)), vary(140, 0.12), "")
		push("con_combustible", at(rint(20, 24)), vary(140, 0.12), "")
		for i := 0; i < rint(2, 4); i++ {
			push("con_taxi", at(rint(2, 28)), vary(28, 0.4), "")
		}
		push("con_pasaje", at(2), 60, "")

		push("con_seguro", at(15), 190, "")
		if rnd() > 0.4 {
			push("con_farmacia", at(rint(3, 27)), vary(55, 0.4), "")
		}
		push("con_streaming", at(12), 49, "")
		push("con_gimnasio", at(2), 130, "")
		for i := 0; i < rint(1, 3); i++ {
			push("con_salidas", at(rint(2, 28)), vary(90, 0.35), "")
		}
		if rnd() > 0.6 {
			push("con_cursos", at(rint(5, 25)), vary(120, 0.2), "")
		}
		if rnd() > 0.55 {
			push("con_ropa", at(rint(5, 27)), vary(160, 0.4), "")
		}
		if rnd() > 0.9 {
			push("con_tecnologia", at(rint(5, 27)), vary(350, 0.5), "Compra de equipo")
		}
	}
	for _, bd := range seedBudgets {
		b.Queue(`insert into public.budgets (user_id, category_id, monthly_limit) values ($1::uuid,$2::uuid,$3::numeric(14,2))`,
			userID, cats[bd.cat], bd.limit)
	}
	return sendBatch(ctx, tx, b)
}

// EnsureDemoUser crea la cuenta demo si no existe (SEED_DEMO=true, solo desarrollo).
func (s *Store) EnsureDemoUser(ctx context.Context, email, name, hash string) error {
	if _, err := s.AccountByEmail(ctx, email); err == nil {
		return nil
	} else if !IsNotFound(err) {
		return err
	}
	_, err := s.CreateUser(ctx, name, email, hash, true)
	return err
}
