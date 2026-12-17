# MONIQ API (Go)

API REST en Go (chi + pgx) sobre PostgreSQL de Supabase. Autenticación propia con JWT (HS256) y bcrypt.

## Puesta en marcha
1. Aplica `../database/001_schema.sql` en Supabase (SQL Editor → Run).
2. `copy .env.example .env` y completa **`DATABASE_URL`** y **`JWT_SECRET`** (ver comentarios del archivo).
3. ```powershell
   cd backend
   go run ./cmd/api          # http://localhost:8080
   ```
   Con `SEED_DEMO=true` se crea `demo@economicbalance.pe` / `Demo2026` con 12 meses de datos.
4. En el frontend: `copy .env.example .env` (en la raíz de `moniq`) con `VITE_API_URL=http://localhost:8080` y `npm run dev`.

## Endpoints (`/api/v1`, JSON camelCase como `src/types/domain.ts`)
| Método | Ruta | Descripción |
|---|---|---|
| POST | `/auth/register` · `/auth/login` | Devuelven `{token, user}` |
| POST | `/auth/password/request` · `/auth/password/reset` | Recuperación con código de 6 dígitos |
| GET | `/auth/me` | Sesión actual |
| PUT | `/auth/profile` · `/auth/password` | Perfil / cambio de contraseña (devuelve token nuevo) |
| GET | `/data` · `/data/export` | Dataset completo del usuario / descarga JSON |
| POST | `/data/clear-movements` · `/data/reset-demo` | Vaciar movimientos / restaurar demo (solo cuenta demo) |
| GET/PUT | `/settings` | Preferencias |
| POST/PATCH/DELETE | `/categories[/{id}]` | `DELETE` con `{strategy:"archive"}` o `{strategy:"reassign", targetId}` |
| POST/PATCH/DELETE | `/concepts[/{id}]` | |
| POST/PUT/DELETE | `/transactions[/{id}]`, `POST /transactions/{id}/restore` | Borrado lógico |
| POST/PATCH/DELETE | `/budgets[/{id}]` | |
| GET | `/healthz` · `/readyz` | Liveness / readiness (ping BD) |

Errores: `{"error":{"message":"…","field":"name"}}` con 400/401/403/404/409/422/429.

## Seguridad
bcrypt (cost 12) · JWT con `token_version` (cambiar contraseña invalida sesiones) · todas las consultas filtran por `user_id` + FKs compuestas en BD · RLS activo sin políticas · rate limiting (global y estricto en `/auth`) · CORS por lista blanca · cuerpos ≤1 MB con campos desconocidos rechazados · códigos de reset hasheados (HMAC), caducan, máx. 5 intentos · en producción el código nunca se devuelve en la respuesta (requiere SMTP).

## Pruebas
```powershell
go vet ./...
go test ./...                                   # unitarias + handlers (sin BD)
$env:MONIQ_TEST_DATABASE_URL="postgres://..."   # BD de PRUEBAS con el esquema aplicado
go test ./internal/store/... -count=1           # integración
./scripts/smoke.ps1 -BaseUrl http://localhost:8080   # end-to-end con la API en marcha
```

## Despliegue
`Dockerfile` incluido (imagen distroless). Variables: las de `.env.example`; en producción `APP_ENV=production`, `SEED_DEMO=false`, `CORS_ORIGINS` con el dominio de Vercel y SMTP configurado.
