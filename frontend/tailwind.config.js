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
          600: '#0F766E',
          700: '#115E59',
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
      boxShadow: { sm: '0 1px 2px 0 rgb(15 23 42 / 0.08)', lg: '0 10px 24px -6px rgb(15 23 42 / 0.2)' },
    },
  },
  plugins: [],
}
