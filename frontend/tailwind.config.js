/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      fontFamily: {
        sans: ['Inter', '-apple-system', 'BlinkMacSystemFont', '"Segoe UI"', 'Roboto', 'sans-serif'],
      },
      colors: {
        brand: {
          DEFAULT: '#16A34A',
          hover: '#15803D',
          tint: '#DCFCE7',
          'tint-text': '#166534',
          border: '#BBF7D0',
        },
        surface: {
          DEFAULT: '#FFFFFF',
          soft: '#F6FAF7',
        },
      },
    },
  },
  plugins: [],
};
