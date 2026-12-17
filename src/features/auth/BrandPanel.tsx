import { motion, useReducedMotion } from 'framer-motion'
import { ArrowDownRight, ArrowUpRight } from 'lucide-react'
import { Logo } from '@/components/brand/Logo'

const BARS = [38, 62, 48, 80, 56, 92, 70]
const EASE = [0.2, 0.8, 0.2, 1] as const

/** Anillo que se dibuja: participación de gastos. */
function Ring({ reduce }: { reduce: boolean }) {
  const r = 38
  const c = 2 * Math.PI * r
  const parts = [
    { share: 0.42, color: 'rgb(var(--on-deep))' },
    { share: 0.27, color: '#F59E5B' },
    { share: 0.19, color: '#5EEAD4' },
    { share: 0.12, color: '#F472B6' },
  ]
  let offset = 0
  return (
    <svg viewBox="0 0 100 100" className="h-full w-full -rotate-90">
      <circle cx="50" cy="50" r={r} fill="none" stroke="rgb(255 255 255 / .08)" strokeWidth="9" />
      {parts.map((p, i) => {
        const len = p.share * c - 3
        const el = (
          <motion.circle
            key={i} cx="50" cy="50" r={r} fill="none" stroke={p.color} strokeWidth="9" strokeLinecap="round"
            strokeDasharray={`${len} ${c}`} strokeDashoffset={-offset}
            initial={reduce ? false : { pathLength: 0, opacity: 0 }} animate={{ pathLength: 1, opacity: 1 }}
            transition={{ delay: 0.5 + i * 0.18, duration: 0.9, ease: EASE }}
          />
        )
        offset += p.share * c
        return el
      })}
    </svg>
  )
}

/** Panel de identidad: escena animada con las piezas del sistema (flujo, categorías, saldo). */
export function BrandPanel() {
  const reduce = !!useReducedMotion()
  const rise = (delay: number) => ({
    initial: reduce ? false as const : { opacity: 0, y: 24, scale: 0.96 },
    animate: { opacity: 1, y: 0, scale: 1 },
    transition: { delay, duration: 0.7, ease: EASE },
  })

  return (
    <aside className="ledger-lines relative hidden overflow-hidden bg-deep text-white lg:flex lg:flex-col lg:justify-between lg:p-12 xl:p-14" aria-label="Acerca de MONIQ">
      {/* Resplandor de acento, estático y sutil */}
      <div aria-hidden className="pointer-events-none absolute -right-32 top-1/3 h-[420px] w-[420px] rounded-full opacity-[0.16] blur-[110px]" style={{ background: 'rgb(var(--on-deep))' }} />

      <Logo size={40} tone="onDark" className="relative" />

      <div className="relative">
        <motion.p {...rise(0.05)} className="eyebrow !text-on-deep">Finanzas personales</motion.p>
        <motion.h2 {...rise(0.12)} className="mt-5 font-display text-[3rem] font-semibold leading-[1.04] tracking-[-0.02em] xl:text-[3.5rem]">
          Cada sol<br />en su lugar<span className="text-on-deep">.</span>
        </motion.h2>
        <motion.p {...rise(0.2)} className="mt-4 max-w-sm text-[15px] leading-relaxed text-white/65">
          Registra lo que entra y lo que sale, ponle límite a cada gasto y mira tu mes completo de un vistazo.
        </motion.p>
      </div>

      {/* Escena */}
      <div aria-hidden className="relative mx-auto h-[330px] w-full max-w-[520px] xl:h-[360px]">
        {/* Tarjeta principal: flujo semanal */}
        <motion.div {...rise(0.35)} className="absolute left-0 top-0 w-[58%] rounded-2xl border border-white/10 bg-white/[0.06] p-5 shadow-[0_20px_60px_-20px_rgb(0_0_0/.6)]">
          <div className="flex items-center justify-between">
            <p className="text-[11px] font-semibold uppercase tracking-[0.14em] text-white/50">Flujo semanal</p>
            <span className="num rounded-full bg-white/10 px-2 py-0.5 text-[11px] font-semibold text-on-deep">+12%</span>
          </div>
          <p className="num mt-2 font-display text-[1.9rem] font-semibold leading-none">S/ 3,277.66</p>
          <div className="mt-5 flex h-[92px] items-end gap-2">
            {BARS.map((h, i) => (
              <motion.div
                key={i} className="flex-1 rounded-t-md"
                style={{ background: i === 5 ? 'rgb(var(--on-deep))' : 'rgb(255 255 255 / .16)', transformOrigin: 'bottom' }}
                initial={reduce ? false : { scaleY: 0 }} animate={{ scaleY: 1, height: `${h}%` }}
                transition={{ delay: 0.7 + i * 0.07, duration: 0.7, ease: EASE }}
              />
            ))}
          </div>
        </motion.div>

        {/* Anillo de categorías */}
        <motion.div {...rise(0.55)} className="absolute right-0 top-[22px] w-[37%] rounded-2xl border border-white/10 bg-white/[0.06] p-4 shadow-[0_20px_60px_-20px_rgb(0_0_0/.6)]">
          <p className="text-[11px] font-semibold uppercase tracking-[0.14em] text-white/50">Por categoría</p>
          <div className="relative mx-auto mt-3 h-[88px] w-[88px]">
            <Ring reduce={reduce} />
            <p className="num absolute inset-0 grid place-items-center font-display text-[1.05rem] font-semibold">42%</p>
          </div>
        </motion.div>

        {/* Movimientos que aparecen */}
        <motion.div {...rise(0.85)} className="absolute bottom-[62px] left-0 w-[60%] animate-float rounded-xl border border-white/10 bg-deep-2/90 px-4 py-3 shadow-[0_16px_40px_-16px_rgb(0_0_0/.7)]">
          <div className="flex items-center gap-3">
            <span className="grid h-8 w-8 place-items-center rounded-lg bg-[#3ECF9E]/15 text-[#6FE0B8]"><ArrowUpRight className="h-4 w-4" /></span>
            <div className="min-w-0 flex-1"><p className="text-[13px] font-semibold">Sueldo mensual</p><p className="text-[11px] text-white/45">Ingreso · hoy</p></div>
            <p className="num text-[13px] font-semibold text-[#6FE0B8]">+ S/ 4,800</p>
          </div>
        </motion.div>

        <motion.div {...rise(1.05)} className="absolute bottom-0 right-0 w-[60%] animate-float-slow rounded-xl border border-white/10 bg-deep-2/90 px-4 py-3 shadow-[0_16px_40px_-16px_rgb(0_0_0/.7)]">
          <div className="flex items-center gap-3">
            <span className="grid h-8 w-8 place-items-center rounded-lg bg-[#FF7A6C]/15 text-[#FF9C90]"><ArrowDownRight className="h-4 w-4" /></span>
            <div className="min-w-0 flex-1"><p className="text-[13px] font-semibold">Supermercado</p><p className="text-[11px] text-white/45">Egreso · ayer</p></div>
            <p className="num text-[13px] font-semibold text-white/75">− S/ 229</p>
          </div>
        </motion.div>
      </div>
    </aside>
  )
}
