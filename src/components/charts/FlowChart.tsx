import { useId } from 'react'
import {
  Area, AreaChart, Bar, BarChart, CartesianGrid, Cell, ComposedChart, Line, ReferenceLine, ResponsiveContainer, Tooltip, XAxis, YAxis,
} from 'recharts'
import { useCurrencySymbol } from '@/hooks/useMoney'
import type { SeriesPoint } from '@/types/domain'
import { ChartTooltip } from './ChartTooltip'
import { useChartTheme, type ChartTheme } from './useChartTheme'

const LABELS = { ingresos: 'Ingresos', egresos: 'Egresos', neto: 'Neto', acumulado: 'Saldo acumulado' }

interface Common { data: SeriesPoint[]; height?: number | `${number}%` }

/** Hace que un gráfico ocupe todo el alto sobrante de su panel (evita huecos al lado de columnas más altas). */
export function ChartFill({ min = 280, children }: { min?: number; children: React.ReactNode }) {
  return <div className="relative flex-1" style={{ minHeight: min }}><div className="absolute inset-0">{children}</div></div>
}

/** Importe corto para ejes: «S/ 350», «S/ 1.4 mil», «S/ 2.1 M». Siempre con la moneda. */
export function useAxisMoney(): (v: number) => string {
  const symbol = useCurrencySymbol()
  return (v: number): string => {
    const abs = Math.abs(v)
    const sign = v < 0 ? '−' : ''
    const trim = (n: number): string => (Number.isInteger(n) ? String(n) : n.toFixed(1))
    if (abs >= 1_000_000) return `${sign}${symbol} ${trim(abs / 1_000_000)} M`
    if (abs >= 1_000) return `${sign}${symbol} ${trim(abs / 1_000)} mil`
    return `${sign}${symbol} ${Math.round(abs)}`
  }
}

const AXIS_W = 72
const tick = (t: ChartTheme) => ({ fill: t.axis, fontSize: 11.5 })

function Defs({ id, items }: { id: string; items: { key: string; color: string; from: number; to: number }[] }) {
  return (
    <defs>
      {items.map((i) => (
        <linearGradient key={i.key} id={`${i.key}-${id}`} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor={i.color} stopOpacity={i.from} /><stop offset="100%" stopColor={i.color} stopOpacity={i.to} />
        </linearGradient>
      ))}
    </defs>
  )
}

const grid = (t: ChartTheme) => <CartesianGrid vertical={false} stroke={t.grid} strokeOpacity={0.9} />

/** Ingresos vs egresos en el tiempo (áreas suaves con degradado). */
export function IncomeExpenseArea({ data, height = 300 }: Common) {
  const t = useChartTheme()
  const axisMoney = useAxisMoney()
  const id = useId().replace(/:/g, '')
  return (
    <ResponsiveContainer width="100%" height={height}>
      <AreaChart data={data} margin={{ top: 12, right: 12, left: 0, bottom: 0 }}>
        <Defs id={id} items={[{ key: 'in', color: t.income, from: 0.34, to: 0 }, { key: 'ex', color: t.expense, from: 0.3, to: 0 }]} />
        {grid(t)}
        <XAxis dataKey="label" tickLine={false} axisLine={false} tick={tick(t)} interval="preserveStartEnd" minTickGap={28} dy={8} />
        <YAxis tickLine={false} axisLine={false} width={AXIS_W} tick={tick(t)} tickFormatter={axisMoney} tickCount={5} />
        <Tooltip cursor={{ stroke: t.axis, strokeDasharray: '3 3', strokeOpacity: 0.5 }} content={<ChartTooltip labels={LABELS} />} />
        <Area type="monotone" dataKey="ingresos" stroke={t.income} strokeWidth={2.4} fill={`url(#in-${id})`} activeDot={{ r: 5.5, strokeWidth: 2.5, stroke: t.surface }} />
        <Area type="monotone" dataKey="egresos" stroke={t.expense} strokeWidth={2.4} fill={`url(#ex-${id})`} activeDot={{ r: 5.5, strokeWidth: 2.5, stroke: t.surface }} />
      </AreaChart>
    </ResponsiveContainer>
  )
}

/**
 * Serie única en barras con degradado. Resalta el valor máximo (con su importe), atenúa el resto
 * y dibuja la línea del promedio para dar lectura inmediata.
 */
export function SingleFlowBars({ data, kind, height = 280 }: Common & { kind: 'ingresos' | 'egresos' }) {
  const t = useChartTheme()
  const axisMoney = useAxisMoney()
  const id = useId().replace(/:/g, '')
  const color = kind === 'ingresos' ? t.income : t.expense
  const values = data.map((d) => d[kind])
  const max = Math.max(0, ...values)
  const maxIdx = max > 0 ? values.indexOf(max) : -1
  const nonZero = values.filter((v) => v > 0)
  const avg = nonZero.length ? nonZero.reduce((a, b) => a + b, 0) / nonZero.length : 0
  const dense = data.length > 20
  const showAvg = nonZero.length > 2 && !(typeof height === 'number' && height < 240)

  return (
    <ResponsiveContainer width="100%" height={height}>
      <BarChart data={data} margin={{ top: 26, right: showAvg ? 78 : 12, left: 0, bottom: 0 }} barCategoryGap={dense ? '18%' : '30%'}>
        <Defs id={id} items={[{ key: 'bar', color, from: 1, to: 0.5 }, { key: 'dim', color, from: 0.62, to: 0.3 }]} />
        {grid(t)}
        <XAxis dataKey="label" tickLine={false} axisLine={false} tick={tick(t)} interval="preserveStartEnd" minTickGap={dense ? 18 : 10} dy={8} />
        <YAxis tickLine={false} axisLine={false} width={AXIS_W} tick={tick(t)} tickFormatter={axisMoney} tickCount={5} domain={[0, 'auto']} />
        <Tooltip cursor={{ fill: t.ink, fillOpacity: 0.05, radius: 8 }} content={<ChartTooltip labels={LABELS} />} />
        {showAvg && (
          <ReferenceLine
            y={avg} stroke={t.axis} strokeDasharray="5 5" strokeOpacity={0.7}
            label={{ value: `Prom. ${axisMoney(avg)}`, position: 'right', fill: t.axis, fontSize: 11 }}
          />
        )}
        <Bar
          dataKey={kind} radius={[8, 8, 3, 3]} maxBarSize={44} animationDuration={700}
          label={({ x, y, width, index }) => {
            if (index !== maxIdx || x === undefined || y === undefined || width === undefined) return <g />
            return <text x={Number(x) + Number(width) / 2} y={Number(y) - 8} textAnchor="middle" fill={color} fontSize={11.5} fontWeight={700}>{axisMoney(max)}</text>
          }}
        >
          {data.map((d, i) => <Cell key={d.key} fill={`url(#${i === maxIdx ? 'bar' : 'dim'}-${id})`} />)}
        </Bar>
      </BarChart>
    </ResponsiveContainer>
  )
}

/** Barras agrupadas ingresos/egresos + línea de saldo acumulado (reportes). */
export function GroupedBars({ data, height = 300, showBalance = true }: Common & { showBalance?: boolean }) {
  const t = useChartTheme()
  const axisMoney = useAxisMoney()
  const id = useId().replace(/:/g, '')
  return (
    <ResponsiveContainer width="100%" height={height}>
      <ComposedChart data={data} margin={{ top: 14, right: showBalance ? 0 : 12, left: 0, bottom: 0 }} barGap={3} barCategoryGap="26%">
        <Defs id={id} items={[{ key: 'in', color: t.income, from: 1, to: 0.5 }, { key: 'ex', color: t.expense, from: 1, to: 0.5 }]} />
        {grid(t)}
        <XAxis dataKey="label" tickLine={false} axisLine={false} tick={tick(t)} interval="preserveStartEnd" minTickGap={16} dy={8} />
        <YAxis yAxisId="flow" tickLine={false} axisLine={false} width={AXIS_W} tick={tick(t)} tickFormatter={axisMoney} tickCount={5} />
        {showBalance && <YAxis yAxisId="bal" orientation="right" tickLine={false} axisLine={false} width={AXIS_W} tick={{ ...tick(t), fill: t.axis }} tickFormatter={axisMoney} tickCount={5} domain={['auto', 'auto']} />}
        <Tooltip cursor={{ fill: t.ink, fillOpacity: 0.05, radius: 8 }} content={<ChartTooltip labels={LABELS} />} />
        <Bar yAxisId="flow" dataKey="ingresos" fill={`url(#in-${id})`} radius={[7, 7, 3, 3]} maxBarSize={26} animationDuration={700} />
        <Bar yAxisId="flow" dataKey="egresos" fill={`url(#ex-${id})`} radius={[7, 7, 3, 3]} maxBarSize={26} animationDuration={700} />
        {showBalance && <Line yAxisId="bal" type="monotone" dataKey="acumulado" stroke={t.ink} strokeWidth={2.2} strokeDasharray="1 0" dot={data.length > 16 ? false : { r: 3, fill: t.surface, stroke: t.ink, strokeWidth: 2 }} activeDot={{ r: 5.5, stroke: t.surface, strokeWidth: 2.5 }} />}
      </ComposedChart>
    </ResponsiveContainer>
  )
}

/** Saldo acumulado: área con línea marcada. */
export function BalanceArea({ data, height = 260 }: Common) {
  const t = useChartTheme()
  const axisMoney = useAxisMoney()
  const id = useId().replace(/:/g, '')
  return (
    <ResponsiveContainer width="100%" height={height}>
      <AreaChart data={data} margin={{ top: 12, right: 12, left: 0, bottom: 0 }}>
        <Defs id={id} items={[{ key: 'bal', color: t.brand, from: 0.38, to: 0 }]} />
        {grid(t)}
        <XAxis dataKey="label" tickLine={false} axisLine={false} tick={tick(t)} interval="preserveStartEnd" minTickGap={28} dy={8} />
        <YAxis tickLine={false} axisLine={false} width={AXIS_W} tick={tick(t)} tickFormatter={axisMoney} tickCount={5} domain={['auto', 'auto']} />
        <Tooltip cursor={{ stroke: t.axis, strokeDasharray: '3 3', strokeOpacity: 0.5 }} content={<ChartTooltip labels={LABELS} />} />
        <Area type="monotone" dataKey="acumulado" stroke={t.brand} strokeWidth={2.6} fill={`url(#bal-${id})`} activeDot={{ r: 5.5, stroke: t.surface, strokeWidth: 2.5 }} />
      </AreaChart>
    </ResponsiveContainer>
  )
}

/** Sparkline sin ejes para la portada del resumen. */
export function Sparkline({ data, color = 'rgb(var(--brand))', height = 64 }: { data: { v: number }[]; color?: string; height?: number }) {
  const id = useId().replace(/:/g, '')
  return (
    <ResponsiveContainer width="100%" height={height}>
      <AreaChart data={data} margin={{ top: 4, right: 0, left: 0, bottom: 0 }}>
        <defs>
          <linearGradient id={`sp-${id}`} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor={color} stopOpacity={0.45} /><stop offset="100%" stopColor={color} stopOpacity={0} />
          </linearGradient>
        </defs>
        <YAxis hide domain={['dataMin', 'dataMax']} />
        <Area type="monotone" dataKey="v" stroke={color} strokeWidth={2} fill={`url(#sp-${id})`} isAnimationActive />
      </AreaChart>
    </ResponsiveContainer>
  )
}
