import adapter from './adapter'
import { simpanSesi, hapusSesi } from './sesi'

export async function login(email, kataSandi) {
  const hasil = await adapter.login(email, kataSandi)

  simpanSesi(hasil.token, hasil.pengguna)

  return hasil.pengguna
}

export async function ambilProfil() {
  return adapter.profil()
}

export async function logout() {
  try {
    await adapter.logout()
  } finally {
    // Sesi lokal selalu dihapus, walaupun server gagal dihubungi.
    hapusSesi()
  }
}