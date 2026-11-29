// Satu-satunya tempat untuk memilih backend aktif (Tugas 3).
// Ubah nilai VITE_BACKEND pada berkas .env menjadi "fiber" atau "laravel",
// lalu restart `npm run dev`.

const DAFTAR_URL = {
  fiber: import.meta.env.VITE_API_FIBER,
  laravel: import.meta.env.VITE_API_LARAVEL,
}

const pilihan = (import.meta.env.VITE_BACKEND || 'fiber').toLowerCase()

if (Object.hasOwn(DAFTAR_URL, pilihan) === false || !DAFTAR_URL[pilihan]) {
  throw new Error(
    `VITE_BACKEND="${pilihan}" tidak valid atau URL-nya belum diisi di .env`
  )
}

export const BACKEND_AKTIF = pilihan
export const URL_API = DAFTAR_URL[pilihan]