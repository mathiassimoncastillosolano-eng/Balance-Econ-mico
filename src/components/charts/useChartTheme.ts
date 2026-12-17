import { useMemo, useSyncExternalStore } from 'react'

export interface ChartTheme {
  dark: boolean
  income: string
  expense: string
  brand: string
  /** Realce sobre fondos profundos (portada, barra lateral). */
  onDeep: string
  grid: string
  axis: string
  surface: string
  ink: string
}

function subscribe(cb: () => void): () => void {
  const observer = new MutationObserver(cb)
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class', 'data-accent'] })
  return () => observer.disconnect()
}

const snapshot = (): string => {
  const el = document.documentElement
  return `${el.classList.contains('dark') ? 'd' : 'l'}|${el.dataset.accent ?? 'azul'}`
}

/** Lee una variable de diseño (canales RGB) y la devuelve como color resuelto para Recharts. */
function token(name: string): string {
  const [r, g, b] = getComputedStyle(document.documentElement).getPropertyValue(name).trim().split(/\s+/)
  return `rgb(${r} ${g} ${b})`
}

/** Paleta de gráficos sincronizada con el tema y el acento activos (Recharts necesita colores resueltos). */
export function useChartTheme(): ChartTheme {
  const key = useSyncExternalStore(subscribe, snapshot, () => 'l|azul')
  // `key` cambia cuando cambian tema o acento; las variables CSS ya están aplicadas en ese momento.
  return useMemo<ChartTheme>(() => {
    void key
    return {
      dark: key.startsWith('d'),
      income: token('--income'), expense: token('--expense'), brand: token('--brand'), onDeep: token('--on-deep'),
      grid: token('--line'), axis: token('--ink-3'), surface: token('--surface'), ink: token('--ink'),
    }
  }, [key])
}
