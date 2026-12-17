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

/** Botón oficial «Continuar con Google» (Google Identity Services). Entrega un ID token que el backend verifica. */
export function GoogleButton({ mode }: { mode: 'login' | 'register' }) {
  const host = useRef<HTMLDivElement>(null)
  const loginWithGoogle = useAuthStore((s) => s.loginWithGoogle)
  const navigate = useNavigate()
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    if (!GOOGLE_ENABLED) return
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
      const width = Math.min(400, Math.max(240, Math.round(host.current.getBoundingClientRect().width)))
      host.current.innerHTML = ''
      window.google.accounts.id.renderButton(host.current, {
        type: 'standard', theme: 'outline', size: 'large', shape: 'pill', logo_alignment: 'left', width, locale: 'es',
        text: mode === 'login' ? 'continue_with' : 'signup_with',
      })
    }).catch(() => alive && setFailed(true))
    return () => { alive = false }
  }, [mode, loginWithGoogle, navigate])

  if (!GOOGLE_ENABLED || failed) return null
  return (
    <div>
      <div ref={host} className="flex min-h-[44px] w-full justify-center" aria-label="Continuar con Google" />
      <div className="my-5 flex items-center gap-3 text-[12.5px] text-ink-3" role="separator">
        <span className="h-px flex-1 bg-line" />o con tu correo<span className="h-px flex-1 bg-line" />
      </div>
    </div>
  )
}
