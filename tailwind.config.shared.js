/** @type {import('tailwindcss').Config} */
import PrimeUI from 'tailwindcss-primeui'

export default {
  content: [
    './index.html',
    './src/**/*.{vue,js,ts,jsx,tsx}',
    '../../../lib/vue/src/**/*.{vue,js,ts}',
  ],
  darkMode: ['selector', '[class~="dark"]'],
  theme: {
    extend: {
      borderColor: {
        DEFAULT: 'var(--p-content-border-color)',
        surface: 'var(--p-content-border-color)',
        // A hovered control's edge, darker than surface in both themes.
        'surface-hover': 'var(--p-form-field-hover-border-color)',
      },
      ringColor: {
        surface: 'var(--p-content-border-color)',
      },
      divideColor: {
        surface: 'var(--p-content-border-color)',
      },
    },
  },
  plugins: [PrimeUI],
}
