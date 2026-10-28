/** @type {import('tailwindcss').Config} */
import PrimeUI from 'tailwindcss-primeui'

// What a piece of text is, each with its size, colour and wrapping, so text
// wraps rather than truncates and a role reads the same everywhere.
const textRoles = ({ addComponents }) =>
  addComponents({
    '.text-item-title': {
      '@apply text-sm font-semibold text-color whitespace-normal break-words': {},
    },
    '.text-body': { '@apply text-sm text-color whitespace-normal break-words': {} },
    '.text-description': { '@apply text-sm text-muted-color whitespace-normal break-words': {} },
    '.text-caption': { '@apply text-xs text-muted-color whitespace-normal break-words': {} },
  })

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
  plugins: [PrimeUI, textRoles],
}
