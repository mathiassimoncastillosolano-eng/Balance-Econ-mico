import { ShieldCheck } from 'lucide-react'
import { Logo } from '@/components/brand/Logo'

const POINTS = [
  { n: '01', title: 'Todo en un solo vistazo', text: 'Lo que entra, lo que sale y lo que te queda, sin hojas de cálculo.' },
  { n: '02', title: 'Límites que te avisan', text: 'Un tope por categoría y una alerta antes de pasarte.' },
  { n: '03', title: 'Tu historial, ordenado', text: 'Cada movimiento con su concepto, editable y recuperable.' },
]

const EXTRACT: { concept: string; amount: string; tone: 'in' | 'out' }[] = [
  { concept: 'Sueldo mensual', amount: '+ S/ 4,800.00', tone: 'in' },
  { concept: 'Alquiler', amount: '− S/ 1,350.00', tone: 'out' },
  { concept: 'Supermercado', amount: '− S/ 229.12', tone: 'out' },
  { concept: 'Asesoría', amount: '+ S/ 450.00', tone: 'in' },
]

/** Panel de identidad: propuesta de valor y un extracto ilustrativo con estética de libro contable. */
export function BrandPanel() {
  return (
    <aside className="ledger-lines relative hidden overflow-hidden bg-deep text-white lg:flex lg:flex-col lg:justify-between lg:p-12 xl:p-16" aria-label="Acerca de MONIQ">
      <div aria-hidden className="absolute inset-y-0 left-12 w-px bg-on-deep/20 xl:left-16" />

      <Logo size={40} tone="onDark" className="relative pl-6" />

      <div className="relative max-w-[520px] pl-6">
        <p className="eyebrow !text-on-deep">Finanzas personales</p>
        <h2 className="mt-5 font-display text-[3rem] font-semibold leading-[1.04] tracking-[-0.02em] xl:text-[3.6rem]">
          Cada sol<br />en su lugar<span className="text-on-deep">.</span>
        </h2>
        <p className="mt-5 max-w-md text-[15.5px] leading-relaxed text-white/65">
          Registra lo que entra y lo que sale, ponle límite a cada gasto y mira tu mes completo de un vistazo.
        </p>

        {/* Extracto ilustrativo */}
        <div aria-hidden className="mt-10 border-y border-white/15 py-5">
          <div className="mb-3 flex items-baseline justify-between">
            <p className="text-[11px] font-semibold uppercase tracking-[0.16em] text-white/45">Extracto · diciembre</p>
            <p className="text-[11px] text-white/35">ejemplo</p>
          </div>
          <ul className="space-y-2.5 text-[14px]">
            {EXTRACT.map((r) => (
              <li key={r.concept} className="flex items-baseline gap-3">
                <span className="text-white/85">{r.concept}</span>
                <span className="min-w-6 flex-1 translate-y-[-3px] border-b border-dotted border-white/25" />
                <span className={`num font-medium ${r.tone === 'in' ? 'text-[#6FE0B8]' : 'text-white/70'}`}>{r.amount}</span>
              </li>
            ))}
          </ul>
          <div className="mt-4 flex items-baseline justify-between border-t-[3px] border-double border-white/25 pt-3">
            <span className="text-[12px] font-semibold uppercase tracking-[0.14em] text-white/55">Saldo disponible</span>
            <span className="num font-display text-[1.7rem] font-semibold">S/ 18,420.50</span>
          </div>
        </div>
      </div>

      <ul className="relative grid gap-6 pl-6 xl:grid-cols-3">
        {POINTS.map(({ n, title, text }) => (
          <li key={n}>
            <p className="font-display text-[1.05rem] text-on-deep">{n}</p>
            <p className="mt-1.5 text-[13.5px] font-semibold">{title}</p>
            <p className="mt-0.5 text-[12.5px] leading-snug text-white/50">{text}</p>
          </li>
        ))}
      </ul>
      <p className="relative mt-8 flex items-center gap-2 pl-6 text-[12px] text-white/40"><ShieldCheck className="h-3.5 w-3.5" /> Versión de demostración: tus datos se guardan solo en este navegador.</p>
    </aside>
  )
}
