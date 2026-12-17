import { animate, AnimatePresence, motion, useMotionValue, useReducedMotion } from 'framer-motion'
import { ArrowDownRight, ArrowUpRight, Check } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Logo } from '@/components/brand/Logo'

const EASE = [0.16, 1, 0.3, 1] as const
const DAYS = ['L', 'M', 'M', 'J', 'V', 'S', 'D']
const BASE = [0.34, 0.58, 0.42, 0.86, 0.5, 0.72, 0.26]
const CAP = 240
const FEED = [
  { name: 'Sueldo mensual', note: 'Ingreso de hoy', amount: '+ S/ 4,800', up: true },
  { name: 'Supermercado', note: 'Egreso de ayer', amount: '- S/ 229', up: false },
  { name: 'Alquiler', note: 'Egreso del 1', amount: '- S/ 1,350', up: false },
  { name: 'Freelance', note: 'Ingreso del lunes', amount: '+ S/ 980', up: true },
] as const
const HEADLINE = ['Cada', 'sol', 'en', 'su', 'lugar.']

const level = (i: number, tick: number): number => Math.min(0.95, Math.max(0.14, BASE[i] + 0.2 * Math.sin(tick * 1.25 + i * 1.7)))
const fmt = (v: number): string => `S/ ${Math.round(v).toLocaleString('en-US')}`

function Counter({ value, instant }: { value: number; instant: boolean }) {
  const mv = useMotionValue(value)
  const [txt, setTxt] = useState(fmt(value))
  useEffect(() => {
    if (instant) return undefined
    const ctl = animate(mv, value, { duration: 1.4, ease: EASE })
    const off = mv.on('change', (v) => setTxt(fmt(v)))
    return () => { ctl.stop(); off() }
  }, [value, instant, mv])
  return <span className="num">{instant ? fmt(value) : txt}</span>
}

/** Panel de identidad del acceso: la semana como un pastillero que se llena, con monedas que caen y un movimiento que entra. */
export function BrandPanel() {
  const reduce = !!useReducedMotion()
  const [tick, setTick] = useState(0)

  useEffect(() => {
    if (reduce) return undefined
    const id = window.setInterval(() => setTick((t) => t + 1), 2800)
    return () => window.clearInterval(id)
  }, [reduce])

  const levels = DAYS.map((_, i) => level(i, tick))
  const total = levels.reduce((a, l) => a + l * CAP, 0)
  const drop = tick % 7
  const feed = FEED[tick % FEED.length]

  return (
    <aside className="relative hidden flex-col justify-between overflow-hidden bg-deep p-12 text-white lg:flex xl:p-14" aria-label="Acerca de MONIQ">
      {/* Aurora: luz del acento que deriva despacio. */}
      <div aria-hidden className="pointer-events-none absolute inset-0">
        <motion.div
          className="absolute -left-[18%] -top-[22%] h-[70%] w-[75%] rounded-full opacity-60 blur-3xl"
          style={{ background: 'radial-gradient(closest-side, rgb(var(--brand) / .55), transparent)' }}
          animate={reduce ? undefined : { x: [0, 60, -20, 0], y: [0, 40, 70, 0] }} transition={{ duration: 22, repeat: Infinity, ease: 'easeInOut' }}
        />
        <motion.div
          className="absolute -bottom-[25%] -right-[20%] h-[75%] w-[80%] rounded-full opacity-50 blur-3xl"
          style={{ background: 'radial-gradient(closest-side, rgb(var(--on-deep) / .32), transparent)' }}
          animate={reduce ? undefined : { x: [0, -70, 10, 0], y: [0, -40, -10, 0] }} transition={{ duration: 26, repeat: Infinity, ease: 'easeInOut' }}
        />
        <div className="ledger-lines absolute inset-0 opacity-60" />
      </div>

      <div className="relative"><Logo size={38} tone="onDark" /></div>

      <div className="relative">
        <h2 className="max-w-[12ch] font-display text-[3.4rem] font-bold leading-[1.02] tracking-[-0.035em] xl:text-[4.2rem]" aria-label="Cada sol en su lugar.">
          {HEADLINE.map((w, i) => (
            <motion.span
              key={w + i} aria-hidden className={`mr-[0.22em] inline-block ${i === HEADLINE.length - 1 ? 'text-on-deep' : ''}`}
              initial={reduce ? false : { opacity: 0, y: 26, filter: 'blur(8px)' }} animate={{ opacity: 1, y: 0, filter: 'blur(0px)' }}
              transition={{ delay: 0.15 + i * 0.09, duration: 0.8, ease: EASE }}
            >{w}</motion.span>
          ))}
        </h2>
        <motion.p
          className="mt-5 max-w-[36ch] text-[17px] leading-snug text-white/70"
          initial={reduce ? false : { opacity: 0, y: 12 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.75, duration: 0.7, ease: EASE }}
        >
          Registra lo que entra y lo que sale. Cada día tiene su compartimento y su tope.
        </motion.p>
      </div>

      <motion.div
        aria-hidden className="relative"
        initial={reduce ? false : { opacity: 0, y: 24 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.5, duration: 0.9, ease: EASE }}
      >
        <div className="mb-3 flex items-end justify-between">
          <span className="text-[13px] font-medium text-white/60">Gastado esta semana</span>
          <span className="font-display text-[1.7rem] font-bold leading-none tracking-[-0.02em]"><Counter value={total} instant={reduce} /></span>
        </div>

        <div className="relative rounded-[22px] bg-white/[.05] p-2.5 ring-1 ring-white/10 backdrop-blur-sm">
          <div className="grid grid-cols-7 gap-2">
            {DAYS.map((d, i) => (
              <div key={i} className="relative h-[168px] overflow-hidden rounded-[14px] bg-white/[.07] ring-1 ring-white/10 xl:h-[184px]">
                <span className="mono absolute left-2 top-1.5 z-10 text-[12px] font-medium text-white/70">{d}</span>
                <span className="absolute inset-x-0 top-[15%] z-10 border-t border-dashed border-white/25" />
                <motion.div
                  className="plastic theme-light absolute inset-x-1.5 bottom-1.5 top-1.5 origin-bottom rounded-[10px]"
                  style={{ ['--t' as string]: `var(--color-plastic-${i + 1})`, ['--g' as string]: 'rgb(255 255 255 / .55)' }}
                  initial={reduce ? false : { scaleY: 0 }} animate={{ scaleY: levels[i] }}
                  transition={{ duration: 1.5, ease: EASE, delay: tick === 0 ? 0.6 + i * 0.07 : 0 }}
                />
              </div>
            ))}
          </div>

          {!reduce && tick > 0 && (
            <motion.span
              key={tick}
              className="mono absolute top-0 z-20 grid h-7 w-7 -translate-x-1/2 place-items-center rounded-full bg-on-deep text-[11px] font-semibold text-deep shadow-lift"
              style={{ left: `calc(10px + (100% - 20px) * ${(drop + 0.5) / 7})` }}
              initial={{ y: -26, opacity: 0, scale: 0.7 }} animate={{ y: [-26, 70, 70], opacity: [0, 1, 0], scale: [0.7, 1, 0.6] }}
              transition={{ duration: 1.1, ease: 'easeIn', times: [0, 0.75, 1] }}
            >S/</motion.span>
          )}
        </div>

        <div className="mt-3 h-[68px]">
          <AnimatePresence mode="wait">
            <motion.div
              key={feed.name}
              className="flex items-center gap-3 rounded-2xl bg-white/[.07] px-4 py-3 ring-1 ring-white/12"
              initial={reduce ? false : { opacity: 0, y: 14 }} animate={{ opacity: 1, y: 0 }} exit={reduce ? undefined : { opacity: 0, y: -10 }} transition={{ duration: 0.45, ease: EASE }}
            >
              <span className={`grid h-9 w-9 shrink-0 place-items-center rounded-xl ${feed.up ? 'bg-income/25 text-white' : 'bg-expense/25 text-white'}`}>
                {feed.up ? <ArrowUpRight className="h-[18px] w-[18px]" /> : <ArrowDownRight className="h-[18px] w-[18px]" />}
              </span>
              <div className="min-w-0 flex-1">
                <p className="truncate text-[14px] font-semibold">{feed.name}</p>
                <p className="mono text-[11.5px] text-white/55">{feed.note}</p>
              </div>
              <span className="num text-[14px] font-semibold">{feed.amount}</span>
              <span className="grid h-6 w-6 place-items-center rounded-full bg-on-deep text-deep"><Check className="h-3.5 w-3.5" strokeWidth={3} /></span>
            </motion.div>
          </AnimatePresence>
        </div>
      </motion.div>
    </aside>
  )
}
