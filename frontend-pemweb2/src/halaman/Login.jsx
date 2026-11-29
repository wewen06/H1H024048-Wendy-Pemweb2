import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { login } from '../api/layananAuth'
import { bacaGalat } from '../api/galat'
import { BACKEND_AKTIF } from '../api/konfigurasi'

export default function Login() {
  const [email, setEmail] = useState('')
  const [kataSandi, setKataSandi] = useState('')
  const [pesanGalat, setPesanGalat] = useState('')
  const [sedangMemuat, setSedangMemuat] = useState(false)

  const navigasi = useNavigate()

  async function tanganiKirim(peristiwa) {
    peristiwa.preventDefault()

    setPesanGalat('')
    setSedangMemuat(true)

    try {
      await login(email, kataSandi)

      navigasi('/mahasiswa')
    } catch (galat) {
      setPesanGalat(bacaGalat(galat).pesan)
    } finally {
      setSedangMemuat(false)
    }
  }

  return (
    <div style={{ maxWidth: 360, margin: '80px auto' }} className="kartu">
      <h1>Masuk</h1>
      <p>
        Backend aktif: <strong>{BACKEND_AKTIF}</strong>
      </p>

      {pesanGalat && <p className="pesan-galat">{pesanGalat}</p>}

      <form onSubmit={tanganiKirim}>
        <div className="baris-isian">
          <label htmlFor="email">Email</label>
          <input
            id="email"
            type="email"
            value={email}
            onChange={(peristiwa) => setEmail(peristiwa.target.value)}
            required
          />
        </div>

        <div className="baris-isian">
          <label htmlFor="kata-sandi">Kata Sandi</label>
          <input
            id="kata-sandi"
            type="password"
            value={kataSandi}
            onChange={(peristiwa) => setKataSandi(peristiwa.target.value)}
            required
          />
        </div>

        <button type="submit" disabled={sedangMemuat}>
          {sedangMemuat ? 'Memproses' : 'Masuk'}
        </button>
      </form>
    </div>
  )
}