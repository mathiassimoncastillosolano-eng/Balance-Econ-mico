import { motion, useReducedMotion } from 'framer-motion'
import { useEffect, useRef, useState } from 'react'
import { APP_CONFIG } from '@/app/config'
import { MARK_PATHS } from '@/components/brand/Logo'

const EXIT_MS = 700
const SKYLINE = [34, 52, 41, 66, 48, 78, 58, 88, 62, 72, 50, 60, 38, 46]

const MESSAGES = [
  'Preparando tu espacio',
  'Ordenando tus cuentas',
  'Calculando tus balances',
  'Todo listo',
]

interface SplashScreenProps {
  /** Duración mínima visible (ms). El progreso visual está sincronizado con este valor. */
  durationMs?: number
  /** Se invoca cuando la animación de salida terminó y el overlay puede desmontarse. */
  onExited: () => void
  /** Se invoca al cumplirse la duración; a partir de aquí la app puede montarse debajo. */
  onReveal: () => void
  /** Indica si la inicialización real terminó (hoy siempre true tras los datos mock). */
  ready: boolean
}

export function SplashScreen({ durationMs = APP_CONFIG.minLoaderMs, onExited, onReveal, ready }: SplashScreenProps) {
  const reduce = useReducedMotion()
  const [progress, setProgress] = useState(0)
  const [elapsedDone, setElapsedDone] = useState(false)
  const [leaving, setLeaving] = useState(false)
  const revealed = useRef(false)

  // Progreso lineal atado al reloj: 0 → 100 % en `durationMs`.
  useEffect(() => {
    const start = performance.now()
    let raf = 0
    const tick = (now: number): void => {
      const t = Math.min(1, (now - start) / durationMs)
      setProgress(t)
      if (t < 1) raf = requestAnimationFrame(tick)
      else setElapsedDone(true)
    }
    raf = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(raf)
  }, [durationMs])

  // La app se revela solo cuando pasaron los 3 s Y la inicialización terminó.
  useEffect(() => {
    if (elapsedDone && ready && !revealed.current) {
      revealed.current = true
      onReveal()
      setLeaving(true)
    }
  }, [elapsedDone, ready, onReveal])

  // Desmonta el overlay cuando terminó la transición de salida (0.7 s).
  useEffect(() => {
    if (!leaving) return
    const id = window.setTimeout(onExited, EXIT_MS + 60)
    return () => window.clearTimeout(id)
  }, [leaving, onExited])

  const message = MESSAGES[Math.min(MESSAGES.length - 1, Math.floor(progress * MESSAGES.length))]
  const pct = Math.round(progress * 100)
  /** Pasó el tiempo mínimo pero la inicialización sigue en curso: barra indeterminada en vez de un 100 % congelado. */
  const waiting = elapsedDone && !ready

  return (
    <motion.div
      className="fixed inset-0 z-[100] flex flex-col items-center justify-center overflow-hidden bg-deep-2 text-white"
      initial={{ opacity: 1 }}
      animate={leaving ? { opacity: 0, scale: reduce ? 1 : 1.04 } : { opacity: 1, scale: 1 }}
      transition={{ duration: EXIT_MS / 1000, ease: [0.4, 0, 0.2, 1] }}
      role="status"
      aria-live="polite"
      aria-label="Cargando MONIQ"
    >
      {/* Atmósfera: papel pautado */}
      <div aria-hidden className="pointer-events-none absolute inset-0">
        <div
          className="ledger-lines absolute inset-0"
          style={{ maskImage: 'radial-gradient(ellipse 70% 60% at 50% 45%, black, transparent)', WebkitMaskImage: 'radial-gradient(ellipse 70% 60% at 50% 45%, black, transparent)' }}
        />
      </div>

      {/* Horizonte de barras que crecen suavemente (eco de los gráficos del sistema) */}
      <div aria-hidden className="pointer-events-none absolute inset-x-0 bottom-0 flex h-[38%] items-end justify-center gap-[2.2%] px-[6%]">
        {SKYLINE.map((h, i) => (
          <motion.div
            key={i} className="flex-1 rounded-t-lg"
            style={{ background: 'linear-gradient(to top, rgb(var(--on-deep) / .0), rgb(var(--on-deep) / .16))', transformOrigin: 'bottom' }}
            initial={reduce ? false : { scaleY: 0, opacity: 0 }} animate={{ scaleY: 1, opacity: 1, height: `${h}%` }}
            transition={{ delay: 0.4 + i * 0.06, duration: 1.1, ease: [0.2, 0.8, 0.2, 1] }}
          />
        ))}
      </div>
      {/* Ondas concéntricas desde el monograma */}
      {!reduce && [0, 1, 2].map((i) => (
        <motion.span
          key={i} aria-hidden className="pointer-events-none absolute left-1/2 top-1/2 -ml-[58px] -mt-[102px] h-[116px] w-[116px] rounded-[32px] border border-on-deep/30"
          initial={{ opacity: 0, scale: 1 }} animate={{ opacity: [0, 0.5, 0], scale: [1, 2.6] }}
          transition={{ delay: 1.2 + i * 0.9, duration: 2.8, repeat: Infinity, ease: 'easeOut' }}
        />
      ))}

      <div className="relative flex flex-col items-center">
        {/* Monograma que se dibuja trazo a trazo */}
        <motion.div
          initial={{ opacity: 0, scale: 0.86 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ duration: 0.7, ease: [0.2, 0.8, 0.2, 1] }}
          className="relative grid h-[116px] w-[116px] place-items-center"
        >
          <motion.div
            aria-hidden
            className="absolute inset-0 rounded-[28px] bg-deep ring-1 ring-white/15"
          />
          <svg width="84" height="84" viewBox="0 0 48 48" fill="none" className="relative">
            <defs>
              <linearGradient id="splash-r" x1="24" y1="10" x2="38" y2="38" gradientUnits="userSpaceOnUse">
                <stop style={{ stopColor: 'rgb(var(--on-deep))' }} /><stop offset="1" style={{ stopColor: 'rgb(var(--on-deep))' }} />
              </linearGradient>
            </defs>
            <motion.path
              d={MARK_PATHS.left} stroke="#fff" strokeWidth="4.6" strokeLinecap="round" strokeLinejoin="round"
              initial={{ pathLength: 0 }} animate={{ pathLength: 1 }}
              transition={{ delay: 0.35, duration: 0.8, ease: 'easeInOut' }}
            />
            <motion.path
              d={MARK_PATHS.right} stroke="url(#splash-r)" strokeWidth="4.6" strokeLinecap="round" strokeLinejoin="round"
              initial={{ pathLength: 0 }} animate={{ pathLength: 1 }}
              transition={{ delay: 1.0, duration: 0.8, ease: 'easeInOut' }}
            />
            <motion.circle
              {...MARK_PATHS.node} fill="#19D3A2"
              initial={{ scale: 0, opacity: 0 }} animate={{ scale: 1, opacity: 1 }}
              style={{ transformOrigin: '35.5px 11.5px' }}
              transition={{ delay: 1.7, type: 'spring', stiffness: 260, damping: 14 }}
            />
          </svg>
        </motion.div>

        {/* Wordmark con aparición escalonada */}
        <div className="mt-8 flex font-display text-[2.1rem] font-semibold leading-none tracking-[0.2em]" aria-hidden>
          {'MONIQ'.split('').map((ch, i) => (
            <motion.span
              key={i}
              initial={{ opacity: 0, y: 14, filter: 'blur(6px)' }}
              animate={{ opacity: 1, y: 0, filter: 'blur(0px)' }}
              transition={{ delay: 0.9 + i * 0.07, duration: 0.55, ease: [0.2, 0.8, 0.2, 1] }}
              className={i >= 3 ? 'text-on-deep' : 'text-white'}
            >
              {ch}
            </motion.span>
          ))}
        </div>
        <motion.p
          initial={{ opacity: 0 }} animate={{ opacity: 0.6 }} transition={{ delay: 1.6, duration: 0.6 }}
          className="mt-3 text-[11px] font-medium uppercase tracking-[0.32em] text-white/60"
        >
          {APP_CONFIG.tagline}
        </motion.p>

        {/* Progreso */}
        <div className="mt-14 w-[min(300px,72vw)]">
          <div className="relative h-[3px] overflow-hidden rounded-full bg-white/10">
            {waiting ? (
              <div className="h-full w-2/5 animate-progress-run rounded-full bg-on-deep" />
            ) : (
              <div className="h-full origin-left rounded-full bg-on-deep" style={{ transform: `scaleX(${progress})` }} />
            )}
          </div>
          <div className="mt-3 flex items-center justify-between text-[12px] text-white/55">
            <span key={waiting ? 'wait' : message} className="animate-fade-in">{waiting ? 'Un momento más' : message}…</span>
            {!waiting && <span className="num font-semibold text-white/80">{pct}%</span>}
          </div>
        </div>
      </div>
    </motion.div>
  )
}
