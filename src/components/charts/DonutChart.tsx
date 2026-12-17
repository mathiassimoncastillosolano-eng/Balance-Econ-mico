import { motion, useReducedMotion } from 'framer-motion'
import { useId, useMemo, useState } from 'react'
import { useMoney } from '@/hooks/useMoney'
import { formatPercent } from '@/utils/format'

export interface DonutDatum { name: string; value: number; color: string }

interface DonutChartProps {
  data: DonutDatum[]
  size?: number
  centerLabel?: string
  centerValue?: number
}

const R = 38
const SW = 12
const C = 2 * Math.PI * R
const GAP = 1.6

/**
 * Dona a medida: anillo con degradado por segmento, pista tenue detrás y lectura al centro.
 * Al pasar el cursor (o enfocar con teclado) el segmento crece, el resto se atenúa y el centro
 * muestra la categoría, su importe y su porcentaje.
 */
export function DonutChart({ data, size = 172, centerLabel, centerValue }: DonutChartProps) {
  const money = useMoney()
  const reduce = !!useReducedMotion()
  const uid = useId().replace(/:/g, '')
  const [active, setActive] = useState<number | null>(null)

  const total = useMemo(() => data.reduce((a, d) => a + Math.max(d.value, 0), 0), [data])
  const arcs = useMemo(() => {
    const gap = data.length > 1 ? GAP : 0
    const lens = data.map((d) => (total > 0 ? Math.max(d.value, 0) / total : 0) * C)
    return data.map((d, i) => ({
      ...d,
      share: total > 0 ? Math.max(d.value, 0) / total : 0,
      len: Math.max(lens[i] - gap, 0.001),
      start: lens.slice(0, i).reduce((a, n) => a + n, 0) + gap / 2,
    }))
  }, [data, total])

  const hit = active !== null ? arcs[active] : null
  const label = hit ? hit.name : centerLabel
  const value = hit ? hit.value : centerValue

  return (
    <div className="relative mx-auto" style={{ width: size, height: size, maxWidth: '100%' }}>
      <svg viewBox="0 0 100 100" className="h-full w-full -rotate-90" role="img" aria-label={`${centerLabel ?? 'Distribución'}: ${data.map((d) => d.name).join(', ')}`}>
        <defs>
          {arcs.map((a, i) => (
            <linearGradient key={a.name} id={`${uid}-g${i}`} x1="0" y1="0" x2="1" y2="1">
              <stop offset="0" style={{ stopColor: `color-mix(in oklab, ${a.color} 72%, white)` }} />
              <stop offset="1" style={{ stopColor: `color-mix(in oklab, ${a.color} 88%, black)` }} />
            </linearGradient>
          ))}
        </defs>
        <circle cx="50" cy="50" r={R} fill="none" strokeWidth={SW} style={{ stroke: 'rgb(var(--surface-3))' }} />
        <circle cx="50" cy="50" r={R - SW / 2 - 3} fill="none" strokeWidth="0.6" style={{ stroke: 'rgb(var(--line))' }} strokeDasharray="1 2.2" />
        {arcs.map((a, i) => {
          const on = active === i
          return (
            <motion.circle
              key={a.name} cx="50" cy="50" r={R} fill="none" stroke={`url(#${uid}-g${i})`}
              strokeWidth={on ? SW + 3 : SW} tabIndex={0} aria-label={`${a.name}: ${formatPercent(a.share * 100)}`}
              style={{ cursor: 'pointer', outline: 'none', transition: 'stroke-width 160ms ease, opacity 160ms ease', opacity: active === null || on ? 1 : 0.35 }}
              strokeDashoffset={-a.start}
              initial={reduce ? false : { strokeDasharray: `0 ${C}` }}
              animate={{ strokeDasharray: `${a.len} ${C - a.len}` }}
              transition={{ duration: 0.9, delay: 0.08 * i, ease: [0.16, 1, 0.3, 1] }}
              onMouseEnter={() => setActive(i)} onMouseLeave={() => setActive(null)}
              onFocus={() => setActive(i)} onBlur={() => setActive(null)}
            />
          )
        })}
      </svg>
      {value !== undefined && (
        <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center px-[16%] text-center">
          <span className="max-w-full truncate text-[12.5px] font-medium text-ink-2">{label}</span>
          <span className="num mt-0.5 whitespace-nowrap font-display text-[1.1rem] font-bold leading-tight text-ink">{money(value, { compact: true })}</span>
          {hit && <span className="num mt-0.5 rounded-full bg-surface-2 px-2 py-px text-[11.5px] font-semibold text-ink-2">{formatPercent(hit.share * 100)}</span>}
        </div>
      )}
    </div>
  )
}
