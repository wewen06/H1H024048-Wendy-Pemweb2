// Adapter backend Fiber (Modul 8).
// Tugasnya menerjemahkan kontrak API Fiber ke bentuk seragam yang dipakai UI.
import klien from '../klien'

export async function login(email, kataSandi) {
  const { data } = await klien.post('/auth/login', {
    email: email,
    kata_sandi: kataSandi,
  })

  return { token: data.data.token, pengguna: data.data.pengguna }
}

export async function profil() {
  const { data } = await klien.get('/auth/profil')

  return data.data
}

export async function logout() {
  await klien.post('/auth/logout')
}

export async function ambilDaftar({ halaman, cari, perHalaman }) {
  const { data } = await klien.get('/mahasiswa', {
    params: {
      halaman: halaman,
      per_halaman: perHalaman,
      cari: cari || undefined,
    },
  })

  return {
    data: data.data,
    meta: {
      halaman: data.meta.halaman,
      perHalaman: data.meta.per_halaman,
      total: data.meta.total,
      totalHalaman: data.meta.total_halaman,
    },
  }
}

export async function ambilDetail(id) {
  const { data } = await klien.get(`/mahasiswa/${id}`)

  return data.data
}

export async function simpan(isian) {
  const { data } = await klien.post('/mahasiswa', isian)

  return data.data
}

export async function hapus(id) {
  await klien.delete(`/mahasiswa/${id}`)
}