// Mengubah galat Axios menjadi bentuk seragam:
// { status, pesan, field: { namaField: 'pesan galat' } }
//
// Dua format validasi didukung:
//  - Fiber   : { sukses:false, pesan, galat:[{ field, pesan }] }
//  - Laravel : { message/pesan, errors:{ field:['pesan', ...] } }

function petakanField(data) {
  const hasil = {}

  if (Array.isArray(data.galat)) {
    for (const butir of data.galat) {
      if (butir.field && !hasil[butir.field]) {
        hasil[butir.field] = butir.pesan
      }
    }
  } else if (data.errors && typeof data.errors === 'object') {
    for (const [nama, isi] of Object.entries(data.errors)) {
      hasil[nama] = Array.isArray(isi) ? isi[0] : String(isi)
    }
  }

  return hasil
}

export function bacaGalat(galat) {
  if (galat.response) {
    const data =
      galat.response.data && typeof galat.response.data === 'object'
        ? galat.response.data
        : {}

    return {
      status: galat.response.status,
      pesan: data.pesan || data.message || 'Terjadi kesalahan pada server',
      field: petakanField(data),
    }
  }

  if (galat.code === 'ECONNABORTED') {
    return { status: 0, pesan: 'Server terlalu lama merespons', field: {} }
  }

  return { status: 0, pesan: 'Tidak dapat menghubungi server', field: {} }
}