import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { APP_CONFIG } from '@/app/config'
import { GOOGLE_ENABLED } from './googleEnabled'
import { useAuthStore } from '@/stores/authStore'
import { notify } from '@/utils/notify'

interface GsiConfig {
  client_id: string
  callback: (r: { credential?: string }) => void
  ux_mode?: 'popup' | 'redirect'
  auto_select?: boolean
  cancel_on_tap_outside?: boolean
}
interface GsiButtonOptions { type?: string; theme?: string; size?: string; text?: string; shape?: string; logo_alignment?: string; width?: number; locale?: string }
declare global {
  interface Window {
    google?: { accounts: { id: { initialize: (c: GsiConfig) => void; renderButton: (el: HTMLElement, o: GsiButtonOptions) => void } } }
  }
}

const SRC = 'https://accounts.google.com/gsi/client'
let loading: Promise<void> | null = null

function loadGsi(): Promise<void> {
  if (window.google?.accounts?.id) return Promise.resolve()
  loading ??= new Promise<void>((resolve, reject) => {
    const s = document.createElement('script')
    s.src = SRC; s.async = true; s.defer = true
    s.onload = () => resolve()
    s.onerror = () => { loading = null; reject(new Error('No se pudo cargar Google')) }
    document.head.appendChild(s)
  })
  return loading
}

const BTN_W = 400

function GoogleG() {
  return (
    <svg viewBox="0 0 48 48" className="h-5 w-5" aria-hidden>
      <path fill="#EA4335" d="M24 9.5c3.5 0 6.6 1.2 9.1 3.6l6.8-6.8C35.9 2.4 30.4 0 24 0 14.6 0 6.5 5.4 2.6 13.2l7.9 6.1C12.4 13.6 17.7 9.5 24 9.5z" />
      <path fill="#4285F4" d="M46.5 24.5c0-1.6-.1-3.1-.4-4.5H24v9h12.7c-.6 3-2.3 5.5-4.8 7.2l7.5 5.8c4.4-4.1 7.1-10.1 7.1-17.5z" />
      <path fill="#FBBC05" d="M10.5 28.7a14.5 14.5 0 0 1 0-9.4l-7.9-6.1a24 24 0 0 0 0 21.6l7.9-6.1z" />
      <path fill="#34A853" d="M24 48c6.5 0 11.9-2.1 15.9-5.8l-7.5-5.8c-2.1 1.4-4.9 2.3-8.4 2.3-6.3 0-11.6-4.1-13.5-9.8l-7.9 6.1C6.5 42.6 14.6 48 24 48z" />
    </svg>
  )
}

/**
 * «Continuar con Google» con el aspecto de MONIQ. El botón oficial de Google (un iframe que no admite estilos)
 * va invisible encima y estirado al ancho completo: el clic lo recibe él, así el flujo sigue siendo el oficial
 * y entrega el ID token que el backend verifica.
 */
export function GoogleButton({ mode }: { mode: 'login' | 'register' }) {
  const host = useRef<HTMLDivElement>(null)
  const box = useRef<HTMLDivElement>(null)
  const loginWithGoogle = useAuthStore((s) => s.loginWithGoogle)
  const navigate = useNavigate()
  const [failed, setFailed] = useState(false)
  const [scale, setScale] = useState(1.1)

  useEffect(() => {
    const el = box.current
    if (!el) return undefined
    const measure = (): void => setScale(Math.max(el.getBoundingClientRect().width, 1) / BTN_W)
    measure()
    const ro = new ResizeObserver(measure)
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  useEffect(() => {
    if (!GOOGLE_ENABLED) return undefined
    let alive = true
    loadGsi().then(() => {
      if (!alive || !host.current || !window.google) return
      window.google.accounts.id.initialize({
        client_id: APP_CONFIG.googleClientId,
        cancel_on_tap_outside: true,
        callback: ({ credential }) => {
          if (!credential) return
          loginWithGoogle(credential, true)
            .then((user) => {
              notify.success(`Bienvenido, ${user.name.split(' ')[0]}`, 'Entraste con tu cuenta de Google.')
              navigate('/dashboard', { replace: true })
            })
            .catch((e: unknown) => notify.error(e, 'No pudimos entrar con Google. Inténtalo de nuevo.'))
        },
      })
      host.current.innerHTML = ''
      window.google.accounts.id.renderButton(host.current, {
        type: 'standard', theme: 'outline', size: 'large', shape: 'rectangular', width: BTN_W, locale: 'es',
        text: mode === 'login' ? 'continue_with' : 'signup_with',
      })
    }).catch(() => alive && setFailed(true))
    return () => { alive = false }
  }, [mode, loginWithGoogle, navigate])

  if (!GOOGLE_ENABLED || failed) return null
  return (
    <div>
      <div ref={box} className="group relative h-11 w-full overflow-hidden rounded-xl">
        <div
          aria-hidden
          className="pointer-events-none absolute inset-0 flex items-center justify-center gap-3 rounded-xl border border-line-strong bg-surface-2/70 text-[14.5px] font-semibold text-ink shadow-sm transition-[background-color,border-color,box-shadow] duration-200 group-hover:border-brand/50 group-hover:bg-brand/10 group-hover:shadow-lift"
        >
          <span className="grid h-7 w-7 place-items-center rounded-full bg-white shadow-sm"><GoogleG /></span>
          {mode === 'login' ? 'Continuar con Google' : 'Registrarme con Google'}
          <span className="absolute inset-y-0 -left-1/3 w-1/4 -skew-x-12 bg-gradient-to-r from-transparent via-white/20 to-transparent opacity-0 transition-[transform,opacity] duration-700 group-hover:translate-x-[520%] group-hover:opacity-100" />
        </div>
        <div
          ref={host} aria-label={mode === 'login' ? 'Continuar con Google' : 'Registrarme con Google'}
          className="absolute left-0 top-0 h-10 origin-top-left overflow-hidden opacity-[0.01]"
          style={{ width: BTN_W, transform: `scale(${scale}, 1.1)` }}
        />
      </div>
      <div className="my-5 flex items-center gap-3 text-[12.5px] text-ink-3" role="separator">
        <span className="h-px flex-1 bg-line" />o con tu correo<span className="h-px flex-1 bg-line" />
      </div>
    </div>
  )
}
