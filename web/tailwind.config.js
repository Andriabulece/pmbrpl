/**
 * Konfigurasi Tailwind sengaja dibiarkan default.
 *
 * Jangan menambahkan `theme.extend.colors` / kustomisasi lain di sini:
 * pipeline PostCSS proyek ini gagal build bila config memuat nilai class
 * Tailwind sebagai string (mis. `"bg-blue-500"`).
 *
 * Untuk konsistensi desain gunakan:
 * - komponen UI bersama di `src/components/ui/` (Button, Badge, Card, ...)
 * - konstanta warna/label status di `src/utils/constants.js`
 *
 * @type {import('tailwindcss').Config}
 */
export default {
  content: ["./index.html", "./src/**/*.{js,jsx}"],
  theme: {
    extend: {},
  },
  plugins: [],
}
