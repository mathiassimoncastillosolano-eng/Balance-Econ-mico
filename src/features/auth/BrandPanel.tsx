import { animate, AnimatePresence, motion, useMotionValue, useReducedMotion, useSpring, useTransform } from 'framer-motion'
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

/** Panel de identidad del acceso: casi sin texto. La semana es un pastillero vivo que se llena, brilla y se inclina con el cursor. */
export function BrandPanel() {
  const reduce = !!useReducedMotion()
  const [tick, setTick] = useState(0)
  const px = useMotionValue(0)
  const py = useMotionValue(0)
  const rotY = useSpring(useTransform(px, [-1, 1], [-7, 7]), { stiffness: 90, damping: 18 })
  const rotX = useSpring(useTransform(py, [-1, 1], [6, -6]), { stiffness: 90, damping: 18 })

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
    <aside
      className="relative hidden flex-col overflow-hidden bg-deep p-10 text-white lg:flex xl:p-14" aria-label="Acerca de MONIQ"
      onMouseMove={(e) => {
        if (reduce) return
        const r = e.currentTarget.getBoundingClientRect()
        px.set(((e.clientX - r.left) / r.width) * 2 - 1)
        py.set(((e.clientY - r.top) / r.height) * 2 - 1)
      }}
      onMouseLeave={() => { px.set(0); py.set(0) }}
    >
      {/* Aurora: luz del acento que deriva despacio. */}
      <div aria-hidden className="pointer-events-none absolute inset-0">
        <motion.div
          className="absolute -left-[20%] -top-[25%] h-[75%] w-[80%] rounded-full opacity-70 blur-3xl"
          style={{ background: 'radial-gradient(closest-side, rgb(var(--brand) / .6), transparent)' }}
          animate={reduce ? undefined : { x: [0, 70, -20, 0], y: [0, 40, 80, 0] }} transition={{ duration: 20, repeat: Infinity, ease: 'easeInOut' }}
        />
        <motion.div
          className="absolute -bottom-[28%] -right-[22%] h-[80%] w-[85%] rounded-full opacity-60 blur-3xl"
          style={{ background: 'radial-gradient(closest-side, rgb(var(--on-deep) / .38), transparent)' }}
          animate={reduce ? undefined : { x: [0, -80, 10, 0], y: [0, -50, -10, 0] }} transition={{ duration: 24, repeat: Infinity, ease: 'easeInOut' }}
        />
        <div className="ledger-lines absolute inset-0 opacity-50" />
      </div>

      <div className="relative"><Logo size={38} tone="onDark" /></div>

      <div className="relative flex flex-1 flex-col justify-center py-8" style={{ perspective: 1100 }}>
        <motion.h2
          className="mb-8 font-display text-[1.9rem] font-semibold leading-tight tracking-[-0.02em] xl:text-[2.2rem]"
          initial={reduce ? false : { opacity: 0, y: 18, filter: 'blur(8px)' }} animate={{ opacity: 1, y: 0, filter: 'blur(0px)' }} transition={{ delay: 0.2, duration: 0.8, ease: EASE }}
        >
          Tu semana, <span className="text-on-deep">en orden.</span>
        </motion.h2>

        <motion.div aria-hidden style={reduce ? undefined : { rotateX: rotX, rotateY: rotY, transformStyle: 'preserve-3d' }} initial={reduce ? false : { opacity: 0, y: 30 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.35, duration: 0.9, ease: EASE }}>
          <div className="mb-4 flex items-end justify-between px-1">
            <span className="text-[13px] font-medium text-white/60">Gastado esta semana</span>
            <span className="font-display text-[2.8rem] font-bold leading-none tracking-[-0.03em] xl:text-[3.4rem]"><Counter value={total} instant={reduce} /></span>
          </div>

          <div className="relative rounded-[26px] bg-white/[.05] p-3 shadow-[0_40px_90px_-30px_rgb(0_0_0/.6)] ring-1 ring-white/12 backdrop-blur-sm">
            <div className="grid grid-cols-7 gap-2.5">
              {DAYS.map((d, i) => (
                <div
                  key={i} className="relative h-[clamp(210px,36vh,340px)] overflow-hidden rounded-2xl bg-white/[.07] ring-1 ring-white/12"
                  style={{ boxShadow: `0 22px 50px -22px color-mix(in oklab, var(--color-plastic-${i + 1}) 55%, transparent)` }}
                >
                  <span className="mono absolute left-2.5 top-2 z-10 text-[12px] font-medium text-white/70">{d}</span>
                  <span className="absolute inset-x-0 top-[14%] z-10 border-t border-dashed border-white/25" />
                  <motion.div
                    className="plastic theme-light absolute inset-x-1.5 bottom-1.5 top-1.5 origin-bottom overflow-hidden rounded-[12px]"
                    style={{ ['--t' as string]: `var(--color-plastic-${i + 1})`, ['--g' as string]: 'rgb(255 255 255 / .55)' }}
                    initial={reduce ? false : { scaleY: 0 }} animate={{ scaleY: levels[i] }}
                    transition={{ duration: 1.5, ease: EASE, delay: tick === 0 ? 0.7 + i * 0.08 : 0 }}
                  >
                    {!reduce && (
                      <motion.span
                        className="absolute inset-y-0 w-1/2 -skew-x-12 bg-gradient-to-r from-transparent via-white/45 to-transparent"
                        initial={{ x: '-160%' }} animate={{ x: '320%' }}
                        transition={{ duration: 2.4, delay: 1.2 + i * 0.35, repeat: Infinity, repeatDelay: 3.6, ease: 'easeInOut' }}
                      />
                    )}
                  </motion.div>
                </div>
              ))}
            </div>

            {!reduce && tick > 0 && (
              <motion.span
                key={tick}
                className="mono absolute top-1 z-20 grid h-8 w-8 -translate-x-1/2 place-items-center rounded-full bg-on-deep text-[12px] font-semibold text-deep shadow-[0_0_28px_rgb(var(--on-deep)/.7)]"
                style={{ left: `calc(12px + (100% - 24px) * ${(drop + 0.5) / 7})` }}
                initial={{ y: -30, opacity: 0, scale: 0.7 }} animate={{ y: [-30, 110, 110], opacity: [0, 1, 0], scale: [0.7, 1.1, 0.6] }}
                transition={{ duration: 1.1, ease: 'easeIn', times: [0, 0.75, 1] }}
              >S/</motion.span>
            )}
          </div>

          <div className="mt-4 h-[68px]" style={{ transform: 'translateZ(40px)' }}>
            <AnimatePresence mode="wait">
              <motion.div
                key={feed.name}
                className="flex items-center gap-3 rounded-2xl bg-white/[.09] px-4 py-3 shadow-[0_20px_40px_-20px_rgb(0_0_0/.5)] ring-1 ring-white/15 backdrop-blur-md"
                initial={reduce ? false : { opacity: 0, y: 16, scale: 0.98 }} animate={{ opacity: 1, y: 0, scale: 1 }} exit={reduce ? undefined : { opacity: 0, y: -10 }} transition={{ duration: 0.45, ease: EASE }}
              >
                <span className={`grid h-9 w-9 shrink-0 place-items-center rounded-xl ${feed.up ? 'bg-income/30' : 'bg-expense/30'}`}>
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
      </div>
    </aside>
  )
}
