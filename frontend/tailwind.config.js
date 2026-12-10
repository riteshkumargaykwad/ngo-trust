/** @type {import('tailwindcss').Config} */
// Design tokens come from docs/design/ui-style-guide.md. Do not add one-off colors in components.
export default {
  content: ['./index.html', './src/**/*.{js,jsx}'],
  theme: {
    container: { center: true, padding: { DEFAULT: '1rem', lg: '1.5rem' }, screens: { '2xl': '1200px' } },
    screens: { sm: '360px', md: '768px', lg: '1280px' },
    extend: {
      colors: {
        primary: {
          50: '#F0FDFA',
          100: '#CCFBF1',
          600: '#0F766E',
          700: '#115E59',
          800: '#134E4A',
          900: '#0B3B38',
        },
        accent: { 500: '#F59E0B' },
        success: '#16A34A',
        info: '#0284C7',
        warning: '#D97706',
        danger: '#DC2626',
        neutral: {
          50: '#F8FAFC',
          200: '#E2E8F0',
          500: '#64748B',
          700: '#334155',
          900: '#0F172A',
        },
      },
      fontFamily: {
        sans: ['"Inter Variable"', 'Inter', 'system-ui', 'sans-serif'],
      },
      borderRadius: { DEFAULT: '8px', lg: '8px' },
      boxShadow: {
        sm: '0 1px 2px 0 rgb(15 23 42 / 0.08)',
        md: '0 6px 16px -4px rgb(15 23 42 / 0.12)',
        lg: '0 10px 24px -6px rgb(15 23 42 / 0.2)',
      },
      // Motion tokens (style guide, section 9). All of them are switched off by prefers-reduced-motion.
      keyframes: {
        'fade-in': { from: { opacity: '0' }, to: { opacity: '1' } },
        'fade-up': { from: { opacity: '0', transform: 'translateY(12px)' }, to: { opacity: '1', transform: 'translateY(0)' } },
        'scale-in': { from: { opacity: '0', transform: 'scale(0.96)' }, to: { opacity: '1', transform: 'scale(1)' } },
        'slide-in-right': { from: { opacity: '0', transform: 'translateX(24px)' }, to: { opacity: '1', transform: 'translateX(0)' } },
        'grow-x': { from: { transform: 'scaleX(0)' }, to: { transform: 'scaleX(1)' } },
        shimmer: { '100%': { transform: 'translateX(100%)' } },
        'draw-line': { from: { 'stroke-dashoffset': '1' }, to: { 'stroke-dashoffset': '0' } },
        float: { '0%,100%': { transform: 'translateY(0)' }, '50%': { transform: 'translateY(-6px)' } },
      },
      animation: {
        'fade-in': 'fade-in 300ms ease-out backwards',
        'fade-up': 'fade-up 450ms cubic-bezier(0.16, 1, 0.3, 1) backwards',
        'scale-in': 'scale-in 200ms ease-out backwards',
        'slide-in-right': 'slide-in-right 300ms cubic-bezier(0.16, 1, 0.3, 1) backwards',
        'grow-x': 'grow-x 900ms cubic-bezier(0.22, 1, 0.36, 1) backwards',
        shimmer: 'shimmer 1.6s infinite',
        'draw-line': 'draw-line 1.2s ease-out backwards',
        float: 'float 5s ease-in-out infinite',
      },
    },
  },
  plugins: [],
}
