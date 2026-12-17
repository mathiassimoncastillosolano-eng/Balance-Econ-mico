import { cn } from '@/utils/cn'

export function Skeleton({ className }: { className?: string }) {
  return <div aria-hidden className={cn('skeleton', className)} />
}

const Panel = ({ className, children }: { className?: string; children?: React.ReactNode }) => (
  <div className={cn('panel p-5 sm:p-6', className)}>{children}</div>
)
const Head = () => <div className="mb-5 space-y-2"><Skeleton className="h-5 w-44" /><Skeleton className="h-3.5 w-60" /></div>
const Title = () => <div className="space-y-2.5"><Skeleton className="h-3 w-28" /><Skeleton className="h-9 w-72" /><Skeleton className="h-3.5 w-52" /></div>
const BAR_HEIGHTS = [40, 65, 50, 80, 58, 90, 70, 45, 62, 76]
const Bars = ({ h = 'h-64' }: { h?: string }) => (
  <div className={cn('flex items-end gap-3', h)}>
    {BAR_HEIGHTS.map((p, i) => <div key={i} className="flex-1" style={{ height: `${p}%` }}><Skeleton className="h-full w-full rounded-t-md" /></div>)}
  </div>
)
const Rows = ({ n = 5 }: { n?: number }) => (
  <div className="space-y-4">{Array.from({ length: n }, (_, i) => (
    <div key={i} className="flex items-center gap-3"><Skeleton className="h-10 w-10 rounded-xl" /><div className="flex-1 space-y-2"><Skeleton className="h-3.5 w-2/5" /><Skeleton className="h-3 w-1/4" /></div><Skeleton className="h-4 w-20" /></div>
  ))}</div>
)
const Kpis = ({ n = 3 }: { n?: number }) => (
  <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">{Array.from({ length: n }, (_, i) => <Panel key={i} className="space-y-3"><Skeleton className="h-3 w-24" /><Skeleton className="h-8 w-36" /><Skeleton className="h-3 w-28" /></Panel>)}</div>
)

export type SkeletonKind = 'dashboard' | 'flow' | 'history' | 'categories' | 'budgets' | 'reports' | 'settings'

/** Esqueleto con la forma de cada módulo; sus bloques aparecen escalonados de arriba hacia abajo (`.page-reveal`). */
export function PageSkeleton({ kind }: { kind: SkeletonKind }) {
  return (
    <div className="page-reveal" aria-busy aria-label="Cargando contenido" role="status">
      <div className="space-y-6">
        <Title />
        {kind === 'dashboard' && (<>
          <Skeleton className="h-[210px] w-full rounded-2xl" />
          <div className="grid gap-6 xl:grid-cols-[minmax(0,1.7fr)_minmax(0,1fr)]"><Panel><Head /><Bars /></Panel><Panel><Head /><Skeleton className="mx-auto h-44 w-44 rounded-full" /></Panel></div>
          <div className="grid gap-6 xl:grid-cols-[minmax(0,1.7fr)_minmax(0,1fr)]"><Panel><Rows n={4} /></Panel><Panel><Rows n={3} /></Panel></div>
        </>)}
        {kind === 'flow' && (<>
          <Kpis />
          <div className="grid gap-6 xl:grid-cols-[minmax(0,1.7fr)_minmax(0,1fr)]"><Panel><Head /><Bars /></Panel><Panel><Head /><Rows n={4} /></Panel></div>
        </>)}
        {kind === 'history' && (<>
          <Skeleton className="h-12 w-full rounded-xl" />
          <Panel><Rows n={8} /></Panel>
        </>)}
        {kind === 'categories' && (
          <div className="grid gap-4 sm:grid-cols-2 2xl:grid-cols-4">{Array.from({ length: 8 }, (_, i) => <Panel key={i} className="space-y-3"><Skeleton className="h-11 w-11 rounded-xl" /><Skeleton className="h-4 w-28" /><Skeleton className="h-3 w-20" /></Panel>)}</div>
        )}
        {kind === 'budgets' && (<>
          <Kpis />
          <div className="grid gap-4 md:grid-cols-2">{Array.from({ length: 4 }, (_, i) => <Panel key={i}><Rows n={1} /><Skeleton className="mt-4 h-2 w-full rounded-full" /></Panel>)}</div>
        </>)}
        {kind === 'reports' && (<>
          <Kpis n={3} />
          <div className="grid gap-6 xl:grid-cols-2"><Panel><Head /><Bars h="h-60" /></Panel><Panel><Head /><Bars h="h-60" /></Panel></div>
        </>)}
        {kind === 'settings' && (<Panel><Head /><Rows n={4} /></Panel>)}
      </div>
    </div>
  )
}

export function skeletonKindFor(pathname: string): SkeletonKind {
  if (pathname.startsWith('/ingresos') || pathname.startsWith('/egresos')) return 'flow'
  if (pathname.startsWith('/movimientos')) return 'history'
  if (pathname.startsWith('/categorias')) return 'categories'
  if (pathname.startsWith('/presupuestos')) return 'budgets'
  if (pathname.startsWith('/reportes')) return 'reports'
  if (pathname.startsWith('/configuracion')) return 'settings'
  return 'dashboard'
}
