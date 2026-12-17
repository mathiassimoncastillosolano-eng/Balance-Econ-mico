package store

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/moniq/api/internal/domain"
	"github.com/moniq/api/internal/httpx"
)

// Account es un usuario con datos de autenticación.
type Account struct {
	domain.User
	PasswordHash string
	TokenVersion int
	IsDemo       bool
}

const accountCols = `id::text, name, email, created_at, coalesce(password_hash,''), token_version, is_demo`

func scanAccount(row pgx.Row) (Account, error) {
	var a Account
	err := row.Scan(&a.ID, &a.Name, &a.Email, &a.CreatedAt, &a.PasswordHash, &a.TokenVersion, &a.IsDemo)
	return a, err
}

func (s *Store) AccountByEmail(ctx context.Context, email string) (Account, error) {
	a, err := scanAccount(s.Pool.QueryRow(ctx, `select `+accountCols+` from public.users where email = $1`, email))
	if isNoRows(err) {
		return a, errNotFound
	}
	return a, err
}

func (s *Store) AccountByID(ctx context.Context, id string) (Account, error) {
	a, err := scanAccount(s.Pool.QueryRow(ctx, `select `+accountCols+` from public.users where id = $1::uuid`, id))
	if isNoRows(err) {
		return a, errNotFound
	}
	return a, err
}

func IsNotFound(err error) bool { return err == errNotFound }

// CreateUser crea el usuario, sus ajustes y el catálogo inicial (o el demo) en una transacción.
func (s *Store) CreateUser(ctx context.Context, name, email, hash string, demo bool) (Account, error) {
	return s.createUser(ctx, name, email, hash, "", "", demo)
}

func (s *Store) createUser(ctx context.Context, name, email, hash, googleSub, avatar string, demo bool) (Account, error) {
	var acc Account
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx,
			`insert into public.users (name, email, password_hash, google_sub, avatar_url, is_demo)
			 values ($1,$2,nullif($3,''),nullif($4,''),nullif($5,''),$6) returning `+accountCols,
			name, email, hash, googleSub, avatar, demo)
		var err error
		if acc, err = scanAccount(row); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `insert into public.user_settings (user_id) values ($1::uuid)`, acc.ID); err != nil {
			return err
		}
		if demo {
			return seedDemo(ctx, tx, acc.ID, s.Today())
		}
		return seedStarter(ctx, tx, acc.ID)
	})
	if isUnique(err, "users_email") {
		return Account{}, httpx.Conflict("Este correo ya está registrado.", "email")
	}
	return acc, err
}

// GoogleAccount devuelve la cuenta asociada a una identidad de Google, en este orden:
// 1) la que ya tiene ese google_sub; 2) la que tiene el mismo correo (se vincula; Google ya verificó el correo);
// 3) una cuenta nueva sin contraseña.
func (s *Store) GoogleAccount(ctx context.Context, sub, email, name, avatar string) (Account, error) {
	a, err := scanAccount(s.Pool.QueryRow(ctx, `select `+accountCols+` from public.users where google_sub = $1`, sub))
	if err == nil {
		return a, nil
	}
	if !isNoRows(err) {
		return a, err
	}
	a, err = s.AccountByEmail(ctx, email)
	if err == nil {
		if _, err = s.Pool.Exec(ctx,
			`update public.users set google_sub=$2, avatar_url=coalesce(avatar_url, nullif($3,'')) where id=$1::uuid`,
			a.ID, sub, avatar); err != nil {
			return a, err
		}
		return a, nil
	}
	if err != errNotFound {
		return a, err
	}
	if len([]rune(name)) < 2 {
		name = email[:strings.Index(email, "@")]
	}
	return s.createUser(ctx, name, email, "", sub, avatar, false)
}

func (s *Store) UpdateProfile(ctx context.Context, id, name, email string) (domain.User, error) {
	var u domain.User
	err := s.Pool.QueryRow(ctx,
		`update public.users set name=$2, email=$3 where id=$1::uuid returning id::text, name, email, created_at`,
		id, name, email).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if isUnique(err, "users_email") {
		return u, httpx.Conflict("Ese correo ya pertenece a otra cuenta.", "email")
	}
	if isNoRows(err) {
		return u, notFound("Cuenta no encontrada.")
	}
	return u, err
}

// SetPassword cambia la contraseña e invalida los tokens anteriores (token_version+1).
func (s *Store) SetPassword(ctx context.Context, id, hash string) error {
	_, err := s.Pool.Exec(ctx,
		`update public.users set password_hash=$2, token_version=token_version+1 where id=$1::uuid`, id, hash)
	return err
}

// ---- Recuperación de contraseña ----

func (s *Store) CreateReset(ctx context.Context, userID, codeHash string, ttl time.Duration) error {
	return s.WithTx(ctx, func(tx pgx.Tx) error {
		// Invalida códigos anteriores.
		if _, err := tx.Exec(ctx, `update public.password_resets set used_at=now() where user_id=$1::uuid and used_at is null`, userID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`insert into public.password_resets (user_id, code_hash, expires_at) values ($1::uuid,$2,$3)`,
			userID, codeHash, time.Now().Add(ttl))
		return err
	})
}

const maxResetAttempts = 5

// ConsumeReset verifica el código con `match` y, si es correcto, lo marca como usado.
// Cuenta intentos fallidos y bloquea el código tras 5.
func (s *Store) ConsumeReset(ctx context.Context, userID string, match func(hash string) bool) error {
	bad := httpx.Invalid("El código no es válido o ha caducado.", "code")
	var failed bool
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		var id, hash string
		var attempts int16
		err := tx.QueryRow(ctx,
			`select id::text, code_hash, attempts from public.password_resets
			  where user_id=$1::uuid and used_at is null and expires_at > now()
			  order by created_at desc limit 1 for update`, userID).Scan(&id, &hash, &attempts)
		if isNoRows(err) {
			failed = true
			return nil
		}
		if err != nil {
			return err
		}
		if attempts >= maxResetAttempts {
			failed = true
			return nil
		}
		if !match(hash) {
			failed = true
			_, err = tx.Exec(ctx, `update public.password_resets set attempts=attempts+1 where id=$1::uuid`, id)
			return err
		}
		_, err = tx.Exec(ctx, `update public.password_resets set used_at=now() where id=$1::uuid`, id)
		return err
	})
	if err != nil {
		return err
	}
	if failed {
		return bad
	}
	return nil
}

// ---- Ajustes ----

func (s *Store) GetSettings(ctx context.Context, userID string) (domain.Settings, error) {
	var st domain.Settings
	err := s.Pool.QueryRow(ctx,
		`select theme::text, accent::text, currency::text, compact_numbers, default_period::text, sidebar_collapsed
		   from public.user_settings where user_id=$1::uuid`, userID).
		Scan(&st.Theme, &st.Accent, &st.Currency, &st.CompactNumbers, &st.DefaultPeriod, &st.SidebarCollapsed)
	if isNoRows(err) {
		return domain.DefaultSettings(), nil
	}
	return st, err
}

func (s *Store) SaveSettings(ctx context.Context, userID string, st domain.Settings) (domain.Settings, error) {
	_, err := s.Pool.Exec(ctx,
		`insert into public.user_settings (user_id, theme, accent, currency, compact_numbers, default_period, sidebar_collapsed)
		 values ($1::uuid, $2::public.theme_mode, $3::public.accent_key, $4::public.currency_code, $5, $6::public.period_key, $7)
		 on conflict (user_id) do update set theme=excluded.theme, accent=excluded.accent, currency=excluded.currency,
		   compact_numbers=excluded.compact_numbers, default_period=excluded.default_period,
		   sidebar_collapsed=excluded.sidebar_collapsed`,
		userID, st.Theme, st.Accent, st.Currency, st.CompactNumbers, st.DefaultPeriod, st.SidebarCollapsed)
	return st, err
}
