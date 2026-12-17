<#
 Smoke test end-to-end de la API MONIQ. Requiere la API en marcha y la BD con el esquema aplicado.
 Uso: ./scripts/smoke.ps1 -BaseUrl http://localhost:8080
#>
param([string]$BaseUrl = "http://localhost:8080")
$ErrorActionPreference = "Stop"
$api = "$BaseUrl/api/v1"
$script:fail = 0

function Call($method, $path, $body = $null, $token = $null, [int[]]$expect = @(200, 201, 204)) {
  $h = @{}; if ($token) { $h.Authorization = "Bearer $token" }
  $args = @{ Uri = "$api$path"; Method = $method; Headers = $h; SkipHttpErrorCheck = $true; StatusCodeVariable = "sc" }
  if ($body) { $args.Body = ($body | ConvertTo-Json -Depth 6); $args.ContentType = "application/json" }
  $res = Invoke-RestMethod @args
  if ($expect -notcontains $sc) { Write-Host "FAIL $method $path -> $sc" -ForegroundColor Red; $script:fail++ } else { Write-Host "ok   $method $path -> $sc" -ForegroundColor DarkGreen }
  return $res
}

Write-Host "== health"; Invoke-RestMethod "$BaseUrl/readyz" | Out-Null
$sfx = Get-Date -Format "HHmmssfff"
$pass = "Prueba2026"

Write-Host "== auth"
$a = Call POST "/auth/register" @{ name = "Ana Smoke"; email = "ana$sfx@smoke.pe"; password = $pass }
$b = Call POST "/auth/register" @{ name = "Beto Smoke"; email = "beto$sfx@smoke.pe"; password = $pass }
Call POST "/auth/register" @{ name = "Ana Dup"; email = "ANA$sfx@smoke.pe"; password = $pass } -expect 409 | Out-Null
Call POST "/auth/login" @{ email = "ana$sfx@smoke.pe"; password = "mala"; remember = $false } -expect 401 | Out-Null
$ta = $a.token; $tb = $b.token
Call GET "/auth/me" -token $ta | Out-Null
Call GET "/auth/me" -expect 401 | Out-Null

Write-Host "== catálogo"
$cat = Call POST "/categories" @{ name = "Mascotas"; type = "EGRESO"; color = "#19B98A"; icon = "heart"; status = "ACTIVO" } -token $ta
Call POST "/categories" @{ name = " mascotas "; type = "EGRESO"; color = "#19B98A"; icon = "heart"; status = "ACTIVO" } -token $ta -expect 409 | Out-Null
$con = Call POST "/concepts" @{ categoryId = $cat.id; name = "Veterinario"; baseAmount = 80; status = "ACTIVO" } -token $ta
Call POST "/concepts" @{ categoryId = $cat.id; name = "Veterinario"; baseAmount = 80; status = "ACTIVO" } -token $ta -expect 409 | Out-Null

Write-Host "== movimientos"
$today = (Get-Date).ToString("yyyy-MM-dd")
$tx = Call POST "/transactions" @{ conceptId = $con.id; amount = 80.5; date = $today; note = "vacuna" } -token $ta
Call POST "/transactions" @{ conceptId = $con.id; amount = 1.234; date = $today; note = "" } -token $ta -expect 422 | Out-Null
Call POST "/transactions" @{ conceptId = $con.id; amount = 10; date = (Get-Date).AddDays(2).ToString("yyyy-MM-dd"); note = "" } -token $ta -expect 422 | Out-Null
Call PUT "/transactions/$($tx.id)" @{ conceptId = $con.id; amount = 90; date = $today; note = "editado" } -token $ta | Out-Null

Write-Host "== presupuestos"
$bud = Call POST "/budgets" @{ categoryId = $cat.id; limit = 300 } -token $ta
Call POST "/budgets" @{ categoryId = $cat.id; limit = 300 } -token $ta -expect 409 | Out-Null
Call PATCH "/budgets/$($bud.id)" @{ limit = 350 } -token $ta | Out-Null

Write-Host "== aislamiento (B no puede tocar datos de A)"
Call DELETE "/transactions/$($tx.id)" -token $tb -expect 404 | Out-Null
Call PATCH "/categories/$($cat.id)" @{ name = "hack" } -token $tb -expect 404 | Out-Null
Call POST "/transactions" @{ conceptId = $con.id; amount = 5; date = $today; note = "" } -token $tb -expect 422 | Out-Null

Write-Host "== borrar/restaurar/exportar"
Call DELETE "/transactions/$($tx.id)" -token $ta | Out-Null
Call DELETE "/transactions/$($tx.id)" -token $ta -expect 404 | Out-Null
Call POST "/transactions/$($tx.id)/restore" -token $ta | Out-Null
$data = Call GET "/data" -token $ta
if ($data.transactions.Count -lt 1 -or $data.categories.Count -lt 8) { Write-Host "FAIL /data incompleto" -ForegroundColor Red; $script:fail++ }
Call GET "/data/export" -token $ta | Out-Null
Call POST "/data/reset-demo" -token $ta -expect 403 | Out-Null
Call PUT "/settings" @{ theme = "dark"; accent = "violeta"; currency = "USD"; compactNumbers = $true; defaultPeriod = "year"; sidebarCollapsed = $false } -token $ta | Out-Null
Call DELETE "/categories/$($cat.id)" @{ strategy = "archive" } -token $ta | Out-Null

Write-Host "== contraseña"
$new = Call PUT "/auth/password" @{ current = $pass; next = "Nueva2026x" } -token $ta
Call GET "/auth/me" -token $ta -expect 401 | Out-Null   # token viejo invalidado
Call GET "/auth/me" -token $new.token | Out-Null

if ($script:fail -gt 0) { Write-Host "FALLARON $script:fail verificaciones" -ForegroundColor Red; exit 1 }
Write-Host "OK" -ForegroundColor Green
