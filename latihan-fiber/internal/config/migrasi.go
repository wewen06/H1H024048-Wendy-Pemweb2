package config

import (
	"log"

	"latihan-fiber-api/internal/model"
)

func Migrasi() {
	err := DB.AutoMigrate(
		&model.ProgramStudi{},
		&model.Mahasiswa{},
	)
	if err != nil {
		log.Fatal("Gagal menjalankan migrasi: ", err)
	}

	log.Println("Migrasi selesai")
}

func DataAwal() {
	isiProgramStudi()
	isiMahasiswa()
}

func isiProgramStudi() {
	var jumlah int64

	DB.Model(&model.ProgramStudi{}).Count(&jumlah)

	if jumlah > 0 {
		return
	}

	daftar := []model.ProgramStudi{
		{Kode: "TK", Nama: "Teknik Komputer", Jenjang: "S1"},
		{Kode: "IF", Nama: "Informatika", Jenjang: "S1"},
		{Kode: "TE", Nama: "Teknik Elektro", Jenjang: "S1"},
	}

	DB.Create(&daftar)

	log.Println("Data awal program studi dibuat")
}

// isiMahasiswa memindahkan 3 data dummy Modul 6 ke basis data,
// supaya semua pengujian lama (angkatan, urut, nim) tetap bisa dipakai.
func isiMahasiswa() {
	var jumlah int64

	// Unscoped: data yang sudah di-soft-delete tetap dihitung
	DB.Unscoped().Model(&model.Mahasiswa{}).Count(&jumlah)

	if jumlah > 0 {
		return
	}

	var prodi model.ProgramStudi

	err := DB.Where("kode = ?", "TK").First(&prodi).Error
	if err != nil {
		log.Println("Data awal mahasiswa dilewati: program studi TK tidak ditemukan")
		return
	}

	daftar := []model.Mahasiswa{
		{ProgramStudiID: prodi.ID, Nim: "H1A123001", Nama: "Andi Prasetyo", Email: "andi.prasetyo@example.com", Angkatan: 2023, Ipk: 3.45, Aktif: true},
		{ProgramStudiID: prodi.ID, Nim: "H1A123002", Nama: "Bunga Lestari", Email: "bunga.lestari@example.com", Angkatan: 2023, Ipk: 3.80, Aktif: true},
		{ProgramStudiID: prodi.ID, Nim: "H1A124003", Nama: "Citra Ramadhani", Email: "citra.ramadhani@example.com", Angkatan: 2024, Ipk: 3.20, Aktif: true},
	}

	err = DB.Create(&daftar).Error
	if err != nil {
		log.Println("Gagal membuat data awal mahasiswa: ", err)
		return
	}

	log.Println("Data awal mahasiswa dibuat")
}