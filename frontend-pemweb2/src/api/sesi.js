// Pembungkus sessionStorage supaya kunci penyimpanan tidak tersebar di banyak berkas.

const KUNCI_TOKEN = 'token'
const KUNCI_PENGGUNA = 'pengguna'

export function ambilToken() {
  return sessionStorage.getItem(KUNCI_TOKEN)
}

export function ambilPengguna() {
  try {
    return JSON.parse(sessionStorage.getItem(KUNCI_PENGGUNA))
  } catch {
    return null
  }
}

export function simpanSesi(token, pengguna) {
  sessionStorage.setItem(KUNCI_TOKEN, token)
  sessionStorage.setItem(KUNCI_PENGGUNA, JSON.stringify(pengguna ?? null))
}

export function hapusSesi() {
  sessionStorage.removeItem(KUNCI_TOKEN)
  sessionStorage.removeItem(KUNCI_PENGGUNA)
}