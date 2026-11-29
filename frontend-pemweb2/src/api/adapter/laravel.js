// Adapter backend Laravel (Modul 5).
// CATATAN: bentuk request/respons di bawah mengikuti contoh pada modul
// (password, page, meta.current_page, meta.last_page). Jika respons Laravel
// Anda berbeda, ubah di berkas ini saja, halaman UI tidak perlu disentuh.
import klien from '../klien'

function seragamkanPengguna(pengguna) {
  if (!pengguna) {
    return null
  }

  return { ...pengguna, peran: pengguna.peran ?? pengguna.role }
}

export async function login(email, kataSandi) {
  const { data } = await klien.post('/auth/login', {
    email: email,
    password: kataSandi,
  })

  return {
    token: data.data.token,
    pengguna: seragamkanPengguna(data.data.pengguna ?? data.data.user),
  }
}

export async function profil() {
  const { data } = await klien.get('/auth/profil')

  return seragamkanPengguna(data.data)
}

export async function logout() {
  await klien.post('/auth/logout')
}

export async function ambilDaftar({ halaman, cari, perHalaman }) {
  const { data } = await klien.get('/mahasiswa', {
    params: {
      page: halaman,
      per_halaman: perHalaman,
      cari: cari || undefined,
    },
  })

  return {
    data: data.data,
    meta: {
      halaman: data.meta.current_page,
      perHalaman: data.meta.per_page ?? perHalaman,
      total: data.meta.total ?? data.data.length,
      totalHalaman: data.meta.last_page,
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