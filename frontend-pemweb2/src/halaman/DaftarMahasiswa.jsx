import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import {
  ambilDaftarMahasiswa,
  hapusMahasiswa,
} from '../api/layananMahasiswa'
import { bacaGalat } from '../api/galat'
import { ambilPengguna } from '../api/sesi'

export default function DaftarMahasiswa() {
  const lokasi = useLocation()
  const peran = ambilPengguna()?.peran

  const [daftar, setDaftar] = useState([])
  const [meta, setMeta] = useState(null)
  const [halaman, setHalaman] = useState(1)
  const [cari, setCari] = useState('')
  const [kataCari, setKataCari] = useState('')
  const [versi, setVersi] = useState(0)
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const [idDihapus, setIdDihapus] = useState(null)
  const [pesanGalat, setPesanGalat] = useState('')
  const [pesanSukses, setPesanSukses] = useState(lokasi.state?.pesan ?? '')

  // Debounce: kotak pencarian baru "dikirim" 400 ms setelah pengguna berhenti mengetik.
  useEffect(() => {
    const penunda = setTimeout(() => {
      // Hanya bertindak jika kata pencarian benar-benar berubah,
      // supaya pindah halaman tidak ikut tereset ke halaman 1.
      if (cari !== kataCari) {
        setKataCari(cari)
        setHalaman(1)
      }
    }, 400)

    return () => clearTimeout(penunda)
  }, [cari, kataCari])

  // Muat data setiap halaman / kata pencarian / versi (muat ulang) berubah.
  useEffect(() => {
    let dibatalkan = false

    async function muatData() {
      setSedangMemuat(true)
      setPesanGalat('')

      try {
        const hasil = await ambilDaftarMahasiswa({
          halaman: halaman,
          cari: kataCari,
          perHalaman: 10,
        })

        if (dibatalkan === false) {
          setDaftar(hasil.data)
          setMeta(hasil.meta)
        }
      } catch (galat) {
        if (dibatalkan === false) {
          setPesanGalat(bacaGalat(galat).pesan)
        }
      } finally {
        if (dibatalkan === false) {
          setSedangMemuat(false)
        }
      }
    }

    muatData()

    return () => {
      dibatalkan = true
    }
  }, [halaman, kataCari, versi])

  async function tanganiHapus(mahasiswa) {
    const yakin = window.confirm(
      `Hapus ${mahasiswa.nama} (${mahasiswa.nim})? Tindakan ini tidak dapat dibatalkan.`
    )

    if (yakin === false) {
      return
    }

    setIdDihapus(mahasiswa.id)
    setPesanGalat('')
    setPesanSukses('')

    try {
      await hapusMahasiswa(mahasiswa.id)

      setPesanSukses(`Data ${mahasiswa.nama} berhasil dihapus`)

      // Jika yang dihapus adalah satu-satunya data di halaman ini, mundur satu halaman.
      if (daftar.length === 1 && halaman > 1) {
        setHalaman(halaman - 1)
      } else {
        setVersi(versi + 1)
      }
    } catch (galat) {
      setPesanGalat(bacaGalat(galat).pesan)
    } finally {
      setIdDihapus(null)
    }
  }

  const bolehTambah = peran === 'admin' || peran === 'dosen'
  const bolehHapus = peran === 'admin'

  return (
    <div className="wadah">
      <h1>Daftar Mahasiswa</h1>

      <div className="bar-alat">
        <input
          type="search"
          placeholder="Cari nama atau NIM"
          value={cari}
          onChange={(peristiwa) => setCari(peristiwa.target.value)}
        />

        {bolehTambah && (
          <Link to="/mahasiswa/tambah" className="tombol">
            + Tambah
          </Link>
        )}
      </div>

      {sedangMemuat && <p>Memuat data</p>}

      {pesanSukses && <p className="pesan-sukses">{pesanSukses}</p>}

      {pesanGalat && <p className="pesan-galat">{pesanGalat}</p>}

      {sedangMemuat === false && pesanGalat === '' && daftar.length === 0 && (
        <p>Data tidak ditemukan</p>
      )}

      <table>
        <thead>
          <tr>
            <th>NIM</th>
            <th>Nama</th>
            <th>Angkatan</th>
            <th>IPK</th>
            {bolehHapus && <th>Aksi</th>}
          </tr>
        </thead>
        <tbody>
          {daftar.map((mahasiswa) => (
            <tr key={mahasiswa.id}>
              <td>{mahasiswa.nim}</td>
              <td>{mahasiswa.nama}</td>
              <td>{mahasiswa.angkatan}</td>
              <td>{mahasiswa.ipk}</td>
              {bolehHapus && (
                <td>
                  <button
                    className="bahaya"
                    onClick={() => tanganiHapus(mahasiswa)}
                    disabled={idDihapus === mahasiswa.id}
                  >
                    {idDihapus === mahasiswa.id ? 'Menghapus' : 'Hapus'}
                  </button>
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>

      {meta && (
        <div style={{ marginTop: 16 }}>
          <button
            onClick={() => setHalaman(halaman - 1)}
            disabled={halaman <= 1}
          >
            Sebelumnya
          </button>

          <span style={{ margin: '0 12px' }}>
            Halaman {meta.halaman} dari {Math.max(meta.totalHalaman, 1)}
          </span>

          <button
            onClick={() => setHalaman(halaman + 1)}
            disabled={meta.halaman >= meta.totalHalaman}
          >
            Berikutnya
          </button>
        </div>
      )}
    </div>
  )
}