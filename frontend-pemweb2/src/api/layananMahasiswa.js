import adapter from './adapter'

export function ambilDaftarMahasiswa(parameter) {
  return adapter.ambilDaftar(parameter)
}

export function ambilDetailMahasiswa(id) {
  return adapter.ambilDetail(id)
}

export function simpanMahasiswa(data) {
  return adapter.simpan(data)
}

export function hapusMahasiswa(id) {
  return adapter.hapus(id)
}