/** @type {import('tailwindcss').Config} */
const token = (name) => `rgb(var(--${name}) / <alpha-value>)`

export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        canvas: token('canvas'),
        surface: token('surface'),
        'surface-2': token('surface-2'),
        'surface-3': token('surface-3'),
        line: token('line'),
        'line-strong': token('line-strong'),
        ink: token('ink'),
        'ink-2': token('ink-2'),
        'ink-3': token('ink-3'),
        navy: token('navy'),
        deep: token('deep'),
        'deep-2': token('deep-2'),
        'on-deep': token('on-deep'),
        brand: token('brand'),
        'brand-soft': token('brand-soft'),
        'brand-ink': token('brand-ink'),
        income: token('income'),
        'income-soft': token('income-soft'),
        expense: token('expense'),
        'expense-soft': token('expense-soft'),
        warn: token('warn'),
        'warn-soft': token('warn-soft'),
      },
      fontFamily: {
        sans: ['"Instrument Sans Variable"', 'ui-sans-serif', 'system-ui', 'sans-serif'],
        display: ['"Schibsted Grotesk Variable"', 'ui-sans-serif', 'system-ui', 'sans-serif'],
        mono: ['"DM Mono"', 'ui-monospace', 'monospace'],
      },
      borderRadius: { xl: '10px', '2xl': '14px', '3xl': '18px' },
      boxShadow: {
        soft: '0 1px 0 rgb(var(--shadow) / 0.04)',
        lift: '0 1px 0 rgb(var(--shadow) / 0.05), 0 18px 36px -18px rgb(var(--shadow) / 0.35)',
        glow: '0 1px 0 rgb(var(--shadow) / 0.1)',
      },
      keyframes: {
        'fade-in': { from: { opacity: '0' }, to: { opacity: '1' } },
        'rise-in': { from: { opacity: '0', transform: 'translateY(8px)' }, to: { opacity: '1', transform: 'translateY(0)' } },
        float: { '0%,100%': { transform: 'translateY(0)' }, '50%': { transform: 'translateY(-8px)' } },
        'progress-run': { '0%': { transform: 'translateX(-100%)' }, '100%': { transform: 'translateX(260%)' } },
        shimmer: { '100%': { transform: 'translateX(100%)' } },
      },
      animation: {
        'fade-in': 'fade-in .25s ease-out both',
        float: 'float 6s ease-in-out infinite',
        'float-slow': 'float 8s ease-in-out 1s infinite',
        'progress-run': 'progress-run 1.1s ease-in-out infinite',
        'rise-in': 'rise-in .4s cubic-bezier(.2,.8,.2,1) both',
      },
    },
  },
  plugins: [],
}
