import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { simpanMahasiswa } from '../api/layananMahasiswa'
import { bacaGalat } from '../api/galat'
import { DAFTAR_PROGRAM_STUDI } from '../konstanta/programStudi'

const ISIAN_AWAL = {
  program_studi_id: '1',
  nim: '',
  nama: '',
  email: '',
  angkatan: '',
  ipk: '',
  aktif: true,
}

function BarisIsian({ nama, label, galatField, children }) {
  return (
    <div className="baris-isian">
      <label htmlFor={nama}>{label}</label>
      {children}
      {galatField[nama] && <p className="pesan-galat">{galatField[nama]}</p>}
    </div>
  )
}

export default function TambahMahasiswa() {
  const [isian, setIsian] = useState(ISIAN_AWAL)
  const [galatField, setGalatField] = useState({})
  const [pesanGalat, setPesanGalat] = useState('')
  const [sedangMenyimpan, setSedangMenyimpan] = useState(false)

  const navigasi = useNavigate()

  function ubah(peristiwa) {
    const { name, value, type, checked } = peristiwa.target

    setIsian({ ...isian, [name]: type === 'checkbox' ? checked : value })
  }

  async function tanganiKirim(peristiwa) {
    peristiwa.preventDefault()

    setGalatField({})
    setPesanGalat('')
    setSedangMenyimpan(true)

    try {
      await simpanMahasiswa({
        program_studi_id: Number(isian.program_studi_id),
        nim: isian.nim,
        nama: isian.nama,
        email: isian.email,
        angkatan: Number(isian.angkatan),
        ipk: Number(isian.ipk || 0),
        aktif: isian.aktif,
      })

      navigasi('/mahasiswa', {
        state: { pesan: `Mahasiswa ${isian.nama} berhasil ditambahkan` },
      })
    } catch (galat) {
      const hasil = bacaGalat(galat)

      setGalatField(hasil.field)
      setPesanGalat(hasil.pesan)
    } finally {
      setSedangMenyimpan(false)
    }
  }

  return (
    <div className="wadah">
      <h1>Tambah Mahasiswa</h1>

      {pesanGalat && <p className="pesan-galat">{pesanGalat}</p>}

      {/* noValidate: validasi bawaan peramban dimatikan agar pesan dari SERVER tampil */}
      <form onSubmit={tanganiKirim} noValidate className="kartu">
        <BarisIsian
          nama="program_studi_id"
          label="Program Studi"
          galatField={galatField}
        >
          <select
            id="program_studi_id"
            name="program_studi_id"
            value={isian.program_studi_id}
            onChange={ubah}
          >
            {DAFTAR_PROGRAM_STUDI.map((prodi) => (
              <option key={prodi.id} value={prodi.id}>
                {prodi.nama}
              </option>
            ))}
          </select>
        </BarisIsian>

        <BarisIsian nama="nim" label="NIM" galatField={galatField}>
          <input id="nim" name="nim" value={isian.nim} onChange={ubah} />
        </BarisIsian>

        <BarisIsian nama="nama" label="Nama" galatField={galatField}>
          <input id="nama" name="nama" value={isian.nama} onChange={ubah} />
        </BarisIsian>

        <BarisIsian nama="email" label="Email" galatField={galatField}>
          <input
            id="email"
            name="email"
            type="email"
            value={isian.email}
            onChange={ubah}
          />
        </BarisIsian>

        <BarisIsian nama="angkatan" label="Angkatan" galatField={galatField}>
          <input
            id="angkatan"
            name="angkatan"
            type="number"
            value={isian.angkatan}
            onChange={ubah}
          />
        </BarisIsian>

        <BarisIsian nama="ipk" label="IPK" galatField={galatField}>
          <input
            id="ipk"
            name="ipk"
            type="number"
            step="0.01"
            value={isian.ipk}
            onChange={ubah}
          />
        </BarisIsian>

        <div className="baris-isian">
          <label>
            <input
              name="aktif"
              type="checkbox"
              checked={isian.aktif}
              onChange={ubah}
            />{' '}
            Mahasiswa aktif
          </label>
        </div>

        <button type="submit" disabled={sedangMenyimpan}>
          {sedangMenyimpan ? 'Menyimpan' : 'Simpan'}
        </button>{' '}
        <Link to="/mahasiswa" className="tombol sekunder">
          Batal
        </Link>
      </form>
    </div>
  )
}