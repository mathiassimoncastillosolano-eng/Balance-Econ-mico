package store

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/moniq/api/internal/domain"
	"github.com/moniq/api/internal/httpx"
)

// ---------------------------------------------------------------- carga

func (s *Store) LoadData(ctx context.Context, userID string) (domain.UserData, error) {
	d := domain.UserData{
		Categories: []domain.Category{}, Concepts: []domain.Concept{},
		Transactions: []domain.Transaction{}, Budgets: []domain.Budget{},
	}
	rows, err := s.Pool.Query(ctx, `select `+catCols+` from public.categories where user_id=$1::uuid order by created_at, name`, userID)
	if err != nil {
		return d, err
	}
	if d.Categories, err = pgx.CollectRows(rows, scanCategory); err != nil {
		return d, err
	}
	rows, err = s.Pool.Query(ctx, `select `+conCols+` from public.concepts where user_id=$1::uuid order by created_at, name`, userID)
	if err != nil {
		return d, err
	}
	if d.Concepts, err = pgx.CollectRows(rows, scanConcept); err != nil {
		return d, err
	}
	rows, err = s.Pool.Query(ctx, `select `+txCols+` from public.transactions where user_id=$1::uuid order by date, created_at`, userID)
	if err != nil {
		return d, err
	}
	if d.Transactions, err = pgx.CollectRows(rows, scanTransaction); err != nil {
		return d, err
	}
	rows, err = s.Pool.Query(ctx, `select `+budCols+` from public.budgets where user_id=$1::uuid order by created_at`, userID)
	if err != nil {
		return d, err
	}
	d.Budgets, err = pgx.CollectRows(rows, scanBudget)
	return d, err
}

// ---------------------------------------------------------------- categorías

const catCols = `id::text, name, type::text, color, icon, status::text, deleted_at`

func scanCategory(r pgx.CollectableRow) (domain.Category, error) {
	var c domain.Category
	err := r.Scan(&c.ID, &c.Name, &c.Type, &c.Color, &c.Icon, &c.Status, &c.DeletedAt)
	return c, err
}

func (s *Store) CreateCategory(ctx context.Context, userID string, in domain.CategoryInput) (domain.Category, error) {
	rows, err := s.Pool.Query(ctx,
		`insert into public.categories (user_id, name, type, color, icon, status)
		 values ($1::uuid, btrim($2), $3::public.movement_type, $4, $5, $6::public.entity_status) returning `+catCols,
		userID, in.Name, in.Type, strings.ToUpper(in.Color), in.Icon, in.Status)
	if err != nil {
		return domain.Category{}, err
	}
	c, err := pgx.CollectExactlyOneRow(rows, scanCategory)
	if isUnique(err, "categories_user_name") {
		return c, httpx.Conflict("Ya existe una categoría con ese nombre.", "name")
	}
	return c, mapCheck(err)
}

func (s *Store) UpdateCategory(ctx context.Context, userID, id string, p domain.CategoryPatch) (domain.Category, error) {
	var color *string
	if p.Color != nil {
		u := strings.ToUpper(*p.Color)
		color = &u
	}
	rows, err := s.Pool.Query(ctx,
		`update public.categories set
		   name   = coalesce(btrim($3), name),
		   type   = coalesce($4::public.movement_type, type),
		   color  = coalesce($5, color),
		   icon   = coalesce($6, icon),
		   status = coalesce($7::public.entity_status, status)
		 where id=$1::uuid and user_id=$2::uuid and deleted_at is null returning `+catCols,
		id, userID, p.Name, p.Type, color, p.Icon, p.Status)
	if err != nil {
		return domain.Category{}, err
	}
	c, err := pgx.CollectExactlyOneRow(rows, scanCategory)
	switch {
	case isNoRows(err):
		return c, notFound("La categoría no existe.")
	case isUnique(err, "categories_user_name"):
		return c, httpx.Conflict("Ya existe una categoría con ese nombre.", "name")
	}
	if code, _ := pgCode(err); code == "23514" && strings.Contains(err.Error(), "cambiar el tipo") {
		return c, httpx.Invalid("No puedes cambiar el tipo de una categoría que ya tiene conceptos.", "type")
	}
	return c, mapCheck(err)
}

// DeleteCategory elimina lógicamente la categoría. strategy=archive archiva sus conceptos;
// strategy=reassign los mueve a otra categoría del mismo tipo. Siempre archiva sus presupuestos.
func (s *Store) DeleteCategory(ctx context.Context, userID, id string, in domain.DeleteCategoryInput) error {
	return s.WithTx(ctx, func(tx pgx.Tx) error {
		var ctype string
		err := tx.QueryRow(ctx,
			`select type::text from public.categories where id=$1::uuid and user_id=$2::uuid and deleted_at is null for update`,
			id, userID).Scan(&ctype)
		if isNoRows(err) {
			return notFound("La categoría no existe.")
		}
		if err != nil {
			return err
		}
		switch in.Strategy {
		case "reassign":
			if !domain.IsUUID(in.TargetID) || in.TargetID == id {
				return httpx.Invalid("Elige una categoría de destino válida.", "targetId")
			}
			var ttype string
			err := tx.QueryRow(ctx,
				`select type::text from public.categories where id=$1::uuid and user_id=$2::uuid and deleted_at is null for update`,
				in.TargetID, userID).Scan(&ttype)
			if isNoRows(err) {
				return httpx.Invalid("Elige una categoría de destino válida.", "targetId")
			}
			if err != nil {
				return err
			}
			if ttype != ctype {
				return httpx.Invalid("La categoría de destino debe ser del mismo tipo.", "targetId")
			}
			if _, err := tx.Exec(ctx,
				`update public.concepts set category_id=$3::uuid where category_id=$1::uuid and user_id=$2::uuid`,
				id, userID, in.TargetID); err != nil {
				if isUnique(err, "concepts_cat_name") {
					return httpx.Conflict("La categoría de destino ya tiene un concepto con el mismo nombre.", "targetId")
				}
				return err
			}
		case "archive":
			if _, err := tx.Exec(ctx,
				`update public.concepts set deleted_at=now() where category_id=$1::uuid and user_id=$2::uuid and deleted_at is null`,
				id, userID); err != nil {
				return err
			}
		default:
			return httpx.Invalid("Estrategia de eliminación no válida.", "strategy")
		}
		if _, err := tx.Exec(ctx,
			`update public.budgets set deleted_at=now() where category_id=$1::uuid and user_id=$2::uuid and deleted_at is null`,
			id, userID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `update public.categories set deleted_at=now() where id=$1::uuid and user_id=$2::uuid`, id, userID)
		return err
	})
}

// ---------------------------------------------------------------- conceptos

const conCols = `id::text, category_id::text, name, base_amount::float8, status::text, deleted_at`

func scanConcept(r pgx.CollectableRow) (domain.Concept, error) {
	var c domain.Concept
	err := r.Scan(&c.ID, &c.CategoryID, &c.Name, &c.BaseAmount, &c.Status, &c.DeletedAt)
	return c, err
}

func (s *Store) CreateConcept(ctx context.Context, userID string, in domain.ConceptInput) (domain.Concept, error) {
	var live bool
	err := s.Pool.QueryRow(ctx,
		`select true from public.categories where id=$1::uuid and user_id=$2::uuid and deleted_at is null`,
		in.CategoryID, userID).Scan(&live)
	if isNoRows(err) {
		return domain.Concept{}, httpx.Invalid("Selecciona una categoría válida.", "categoryId")
	}
	if err != nil {
		return domain.Concept{}, err
	}
	rows, err := s.Pool.Query(ctx,
		`insert into public.concepts (user_id, category_id, name, base_amount, status)
		 values ($1::uuid, $2::uuid, btrim($3), $4::numeric(14,2), $5::public.entity_status) returning `+conCols,
		userID, in.CategoryID, in.Name, in.BaseAmount, in.Status)
	if err != nil {
		return domain.Concept{}, err
	}
	c, err := pgx.CollectExactlyOneRow(rows, scanConcept)
	if isUnique(err, "concepts_cat_name") {
		return c, httpx.Conflict("Esa categoría ya tiene un concepto con ese nombre.", "name")
	}
	return c, mapCheck(err)
}

func (s *Store) UpdateConcept(ctx context.Context, userID, id string, p domain.ConceptPatch) (domain.Concept, error) {
	var out domain.Concept
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		var curCat, curType string
		err := tx.QueryRow(ctx,
			`select c.category_id::text, k.type::text from public.concepts c join public.categories k on k.id=c.category_id
			  where c.id=$1::uuid and c.user_id=$2::uuid and c.deleted_at is null for update of c`, id, userID).Scan(&curCat, &curType)
		if isNoRows(err) {
			return notFound("El concepto no existe.")
		}
		if err != nil {
			return err
		}
		if p.CategoryID != nil && *p.CategoryID != curCat {
			var newType string
			err := tx.QueryRow(ctx,
				`select type::text from public.categories where id=$1::uuid and user_id=$2::uuid and deleted_at is null`,
				*p.CategoryID, userID).Scan(&newType)
			if isNoRows(err) {
				return httpx.Invalid("Selecciona una categoría válida.", "categoryId")
			}
			if err != nil {
				return err
			}
			if newType != curType {
				return httpx.Invalid("No puedes mover un concepto entre ingresos y egresos.", "categoryId")
			}
		}
		rows, err := tx.Query(ctx,
			`update public.concepts set
			   category_id = coalesce($3::uuid, category_id),
			   name        = coalesce(btrim($4), name),
			   base_amount = coalesce($5::numeric(14,2), base_amount),
			   status      = coalesce($6::public.entity_status, status)
			 where id=$1::uuid and user_id=$2::uuid returning `+conCols,
			id, userID, p.CategoryID, p.Name, p.BaseAmount, p.Status)
		if err != nil {
			return err
		}
		out, err = pgx.CollectExactlyOneRow(rows, scanConcept)
		if isUnique(err, "concepts_cat_name") {
			return httpx.Conflict("Esa categoría ya tiene un concepto con ese nombre.", "name")
		}
		return err
	})
	return out, mapCheck(err)
}

func (s *Store) DeleteConcept(ctx context.Context, userID, id string) error {
	tag, err := s.Pool.Exec(ctx,
		`update public.concepts set deleted_at=now() where id=$1::uuid and user_id=$2::uuid and deleted_at is null`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("El concepto no existe.")
	}
	return nil
}

// ---------------------------------------------------------------- movimientos

const txCols = `id::text, concept_id::text, amount::float8, to_char(date,'YYYY-MM-DD'), note, created_at, updated_at, deleted_at`

func scanTransaction(r pgx.CollectableRow) (domain.Transaction, error) {
	var t domain.Transaction
	err := r.Scan(&t.ID, &t.ConceptID, &t.Amount, &t.Date, &t.Note, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt)
	return t, err
}

// checkConceptUsable valida que el concepto exista y esté activo (salvo que `keep` sea su propio concepto).
func checkConceptUsable(ctx context.Context, tx pgx.Tx, userID, conceptID, keep string) error {
	var cDel, kDel bool
	var cSt, kSt string
	err := tx.QueryRow(ctx,
		`select c.deleted_at is not null, c.status::text, k.deleted_at is not null, k.status::text
		   from public.concepts c join public.categories k on k.id=c.category_id
		  where c.id=$1::uuid and c.user_id=$2::uuid`, conceptID, userID).Scan(&cDel, &cSt, &kDel, &kSt)
	if isNoRows(err) {
		return httpx.Invalid("Selecciona un concepto válido.", "conceptId")
	}
	if err != nil {
		return err
	}
	if conceptID != keep && (cDel || cSt == "INACTIVO" || kDel || kSt == "INACTIVO") {
		return httpx.Invalid("Ese concepto o su categoría están inactivos.", "conceptId")
	}
	return nil
}

func (s *Store) CreateTransaction(ctx context.Context, userID string, in domain.TransactionInput) (domain.Transaction, error) {
	var out domain.Transaction
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		if err := checkConceptUsable(ctx, tx, userID, in.ConceptID, ""); err != nil {
			return err
		}
		rows, err := tx.Query(ctx,
			`insert into public.transactions (user_id, concept_id, amount, date, note)
			 values ($1::uuid, $2::uuid, $3::numeric(14,2), $4::date, btrim($5)) returning `+txCols,
			userID, in.ConceptID, in.Amount, in.Date, in.Note)
		if err != nil {
			return err
		}
		out, err = pgx.CollectExactlyOneRow(rows, scanTransaction)
		return err
	})
	return out, mapCheck(err)
}

func (s *Store) UpdateTransaction(ctx context.Context, userID, id string, in domain.TransactionInput) (domain.Transaction, error) {
	var out domain.Transaction
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		var current string
		err := tx.QueryRow(ctx,
			`select concept_id::text from public.transactions where id=$1::uuid and user_id=$2::uuid and deleted_at is null for update`,
			id, userID).Scan(&current)
		if isNoRows(err) {
			return notFound("El movimiento no existe.")
		}
		if err != nil {
			return err
		}
		if err := checkConceptUsable(ctx, tx, userID, in.ConceptID, current); err != nil {
			return err
		}
		rows, err := tx.Query(ctx,
			`update public.transactions set concept_id=$3::uuid, amount=$4::numeric(14,2), date=$5::date, note=btrim($6)
			  where id=$1::uuid and user_id=$2::uuid returning `+txCols,
			id, userID, in.ConceptID, in.Amount, in.Date, in.Note)
		if err != nil {
			return err
		}
		out, err = pgx.CollectExactlyOneRow(rows, scanTransaction)
		return err
	})
	return out, mapCheck(err)
}

func (s *Store) RemoveTransaction(ctx context.Context, userID, id string) error {
	tag, err := s.Pool.Exec(ctx,
		`update public.transactions set deleted_at=now() where id=$1::uuid and user_id=$2::uuid and deleted_at is null`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("El movimiento no existe.")
	}
	return nil
}

func (s *Store) RestoreTransaction(ctx context.Context, userID, id string) error {
	tag, err := s.Pool.Exec(ctx,
		`update public.transactions set deleted_at=null where id=$1::uuid and user_id=$2::uuid`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("El movimiento no existe.")
	}
	return nil
}

func (s *Store) ClearMovements(ctx context.Context, userID string) error {
	_, err := s.Pool.Exec(ctx,
		`update public.transactions set deleted_at=now() where user_id=$1::uuid and deleted_at is null`, userID)
	return err
}

// ---------------------------------------------------------------- presupuestos

const budCols = `id::text, category_id::text, monthly_limit::float8, deleted_at`

func scanBudget(r pgx.CollectableRow) (domain.Budget, error) {
	var b domain.Budget
	err := r.Scan(&b.ID, &b.CategoryID, &b.Limit, &b.DeletedAt)
	return b, err
}

func (s *Store) CreateBudget(ctx context.Context, userID, categoryID string, limit float64) (domain.Budget, error) {
	var ctype string
	err := s.Pool.QueryRow(ctx,
		`select type::text from public.categories where id=$1::uuid and user_id=$2::uuid and deleted_at is null`,
		categoryID, userID).Scan(&ctype)
	if isNoRows(err) || (err == nil && ctype != domain.TypeEgreso) {
		return domain.Budget{}, httpx.Invalid("Elige una categoría de egresos.", "categoryId")
	}
	if err != nil {
		return domain.Budget{}, err
	}
	rows, err := s.Pool.Query(ctx,
		`insert into public.budgets (user_id, category_id, monthly_limit) values ($1::uuid,$2::uuid,$3::numeric(14,2)) returning `+budCols,
		userID, categoryID, limit)
	if err != nil {
		return domain.Budget{}, err
	}
	b, err := pgx.CollectExactlyOneRow(rows, scanBudget)
	if isUnique(err, "budgets_category") {
		return b, httpx.Conflict("Esa categoría ya tiene un presupuesto.", "categoryId")
	}
	return b, mapCheck(err)
}

func (s *Store) UpdateBudget(ctx context.Context, userID, id string, limit float64) (domain.Budget, error) {
	rows, err := s.Pool.Query(ctx,
		`update public.budgets set monthly_limit=$3::numeric(14,2) where id=$1::uuid and user_id=$2::uuid and deleted_at is null returning `+budCols,
		id, userID, limit)
	if err != nil {
		return domain.Budget{}, err
	}
	b, err := pgx.CollectExactlyOneRow(rows, scanBudget)
	if isNoRows(err) {
		return b, notFound("El presupuesto no existe.")
	}
	return b, mapCheck(err)
}

func (s *Store) RemoveBudget(ctx context.Context, userID, id string) error {
	tag, err := s.Pool.Exec(ctx,
		`update public.budgets set deleted_at=now() where id=$1::uuid and user_id=$2::uuid and deleted_at is null`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("El presupuesto no existe.")
	}
	return nil
}

// ---------------------------------------------------------------- reset demo

// ResetDemo reemplaza todos los datos del usuario por el dataset demo (solo cuentas demo).
func (s *Store) ResetDemo(ctx context.Context, userID string) error {
	return s.WithTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `delete from public.categories where user_id=$1::uuid`, userID); err != nil { // cascada
			return err
		}
		return seedDemo(ctx, tx, userID, s.Today())
	})
}

// mapCheck convierte violaciones CHECK/trigger (23514) en 422 y deja pasar el resto.
func mapCheck(err error) error {
	if err == nil {
		return nil
	}
	if code, _ := pgCode(err); code == "23514" {
		return httpx.Invalid("Los datos enviados no cumplen las reglas de validación.")
	}
	return err
}
