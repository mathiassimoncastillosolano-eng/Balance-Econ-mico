import { ServiceError } from '../types'

/** URL base de la API (sin barra final). Vacía → se usan los servicios mock. */
export const API_URL = ((import.meta.env.VITE_API_URL as string | undefined) ?? '').replace(/\/+$/, '')

const TOKEN_KEY = 'moniq:v1:token'
export const SESSION_EXPIRED_EVENT = 'moniq:session-expired'

export const tokenStore = {
  get(): string | null {
    try { return localStorage.getItem(TOKEN_KEY) ?? sessionStorage.getItem(TOKEN_KEY) } catch { return null }
  },
  /** remember=true persiste en localStorage; si no, solo en la pestaña (sessionStorage). */
  set(token: string, remember: boolean): void {
    this.clear()
    try { (remember ? localStorage : sessionStorage).setItem(TOKEN_KEY, token) } catch { /* modo privado */ }
  },
  /** Conserva el tipo de almacenamiento actual (p. ej. tras cambiar la contraseña). */
  replace(token: string): void {
    try {
      if (localStorage.getItem(TOKEN_KEY)) localStorage.setItem(TOKEN_KEY, token)
      else sessionStorage.setItem(TOKEN_KEY, token)
    } catch { /* noop */ }
  },
  clear(): void {
    try { localStorage.removeItem(TOKEN_KEY); sessionStorage.removeItem(TOKEN_KEY) } catch { /* noop */ }
  },
}

interface ErrorBody { error?: { message?: string; field?: string } }

async function send(method: string, path: string, body?: unknown): Promise<Response> {
  const token = tokenStore.get()
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (token) headers.Authorization = `Bearer ${token}`
  let res: Response
  try {
    res = await fetch(`${API_URL}/api/v1${path}`, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) })
  } catch {
    throw new ServiceError('No pudimos conectar con el servidor. Revisa tu conexión e inténtalo de nuevo.')
  }
  if (res.ok) return res

  let parsed: ErrorBody = {}
  try { parsed = (await res.json()) as ErrorBody } catch { /* cuerpo vacío */ }
  const isAuthEndpoint = path.startsWith('/auth/login') || path.startsWith('/auth/register') || path.startsWith('/auth/password/')
  if (res.status === 401 && token && !isAuthEndpoint) {
    tokenStore.clear()
    window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT))
  }
  const fallback = res.status === 429 ? 'Demasiadas solicitudes. Espera un momento.' : 'Ocurrió un error inesperado. Inténtalo nuevamente.'
  throw new ServiceError(parsed.error?.message ?? fallback, parsed.error?.field)
}

export async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await send(method, path, body)
  return res.status === 204 ? (undefined as T) : ((await res.json()) as T)
}

export async function requestText(method: string, path: string): Promise<string> {
  return (await send(method, path)).text()
}

/**
 * Despierta el backend antes de usarlo: consulta `/healthz` (el health check de Render) hasta que
 * responda OK. Un servicio dormido tarda en arrancar, así que se reintenta con pausa corta en lugar
 * de lanzar la primera petición real y esperar a ciegas. Nunca lanza: tras `maxWaitMs` devuelve
 * `false` y la app continúa (las peticiones posteriores mostrarán su propio error si sigue caído).
 */
export async function warmUpBackend(maxWaitMs = 120_000): Promise<boolean> {
  if (!API_URL) return true
  const deadline = Date.now() + maxWaitMs
  while (Date.now() < deadline) {
    const ctrl = new AbortController()
    const timer = window.setTimeout(() => ctrl.abort(), 12_000)
    try {
      const res = await fetch(`${API_URL}/healthz`, { cache: 'no-store', signal: ctrl.signal })
      if (res.ok) return true
    } catch { /* dormido o arrancando: se reintenta */ }
    finally { window.clearTimeout(timer) }
    await new Promise((r) => setTimeout(r, 2_000))
  }
  return false
}
