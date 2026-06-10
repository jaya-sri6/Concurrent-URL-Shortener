/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      boxShadow: {
        glass: '0 10px 30px rgba(15, 23, 42, 0.12)'
      }
    }
  },
  plugins: []
}
