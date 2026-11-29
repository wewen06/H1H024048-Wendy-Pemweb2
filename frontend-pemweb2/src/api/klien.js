import axios from 'axios'
import { URL_API } from './konfigurasi'
import { ambilToken, hapusSesi } from './sesi'

const klien = axios.create({
  baseURL: URL_API,
  headers: {
    Accept: 'application/json',
    'Content-Type': 'application/json',
  },
  timeout: 10000,
})

// Interceptor permintaan: sisipkan token pada setiap panggilan.
klien.interceptors.request.use((konfigurasi) => {
  const token = ambilToken()

  if (token) {
    konfigurasi.headers.Authorization = `Bearer ${token}`
  }

  return konfigurasi
})

// Interceptor respons: tangani token kedaluwarsa/dicabut secara terpusat.
// Pengalihan hanya dilakukan jika sebelumnya memang ada token (sesi berjalan).
// Tanpa pengecekan ini, salah kata sandi saat login (401) akan memuat ulang
// halaman dan pesan galat di form hilang.
klien.interceptors.response.use(
  (respons) => respons,
  (galat) => {
    const sedangLogin = ambilToken() !== null

    if (galat.response && galat.response.status === 401 && sedangLogin) {
      hapusSesi()
      window.location.href = '/login'
    }

    return Promise.reject(galat)
  }
)

export default klien