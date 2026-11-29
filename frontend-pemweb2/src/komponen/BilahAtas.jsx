import { Link, useNavigate } from 'react-router-dom'
import { logout } from '../api/layananAuth'
import { ambilPengguna } from '../api/sesi'
import { BACKEND_AKTIF } from '../api/konfigurasi'

export default function BilahAtas() {
  const navigasi = useNavigate()
  const pengguna = ambilPengguna()

  async function tanganiKeluar() {
    try {
      await logout()
    } catch {
      // Galat jaringan diabaikan: sesi lokal tetap sudah dihapus.
    }

    navigasi('/login', { replace: true })
  }

  return (
    <header className="bilah-atas">
      <strong>Pemweb2</strong>
      <Link to="/mahasiswa">Daftar Mahasiswa</Link>
      <span className="ruang" />
      <span className="lencana">Backend: {BACKEND_AKTIF}</span>
      {pengguna && (
        <span>
          {pengguna.nama} ({pengguna.peran})
        </span>
      )}
      <button className="sekunder" onClick={tanganiKeluar}>
        Keluar
      </button>
    </header>
  )
}