# Base de datos MONIQ (Supabase)

1. Crea el proyecto en Supabase.
2. **SQL Editor → New query**, pega el contenido de `001_schema.sql` y pulsa **Run**. Es idempotente.
3. Comprueba: `select tablename, rowsecurity from pg_tables where schemaname='public' order by 1;` → 7 tablas con RLS activo.
4. Copia en `backend/.env` la cadena de **Project Settings → Database → Connection string** (Session pooler, puerto 5432) como `DATABASE_URL`.

Tablas: `users`, `password_resets`, `user_settings`, `categories`, `concepts`, `transactions`, `budgets`.
El usuario demo (`demo@economicbalance.pe`) y sus 12 meses de datos los crea la API al arrancar con `SEED_DEMO=true`.

Notas de diseño: FKs compuestas `(id, user_id)` impiden referenciar datos de otro usuario; nombres únicos solo entre registros vigentes (borrado lógico); RLS sin políticas porque solo la API accede a la BD.
