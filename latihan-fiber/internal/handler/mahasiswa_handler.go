package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"latihan-fiber-api/internal/model"
	"latihan-fiber-api/internal/repository"
	"latihan-fiber-api/internal/validasi"
)

func DaftarMahasiswa(c fiber.Ctx) error {
	halaman, perHalaman := bacaPaginasi(c)

	// Validasi dari Modul 6 dipertahankan: angkatan harus angka
	angkatan := 0
	teksAngkatan := c.Query("angkatan", "")
	if teksAngkatan != "" {
		nilai, err := strconv.Atoi(teksAngkatan)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Parameter angkatan harus berupa angka")
		}
		angkatan = nilai
	}

	// Validasi dari Modul 6 dipertahankan: urut hanya nama atau ipk
	urut := c.Query("urut", "")
	if urut != "" && urut != "nama" && urut != "ipk" {
		return fiber.NewError(fiber.StatusBadRequest, "Parameter urut harus berupa nama atau ipk")
	}

	filter := repository.FilterMahasiswa{
		Cari:       c.Query("cari", ""),
		Angkatan:   angkatan,
		Urut:       urut,
		Halaman:    halaman,
		PerHalaman: perHalaman,
	}

	daftar, total, err := repository.Ambil(filter)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   daftar,
		"meta": fiber.Map{
			"halaman":       halaman,
			"per_halaman":   perHalaman,
			"total":         total,
			"total_halaman": hitungTotalHalaman(total, perHalaman),
		},
	})
}

func DetailMahasiswa(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID harus berupa angka")
	}

	mahasiswa, err := repository.AmbilPerId(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "Mahasiswa tidak ditemukan")
		}

		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   mahasiswa,
	})
}

// DetailByNim dipertahankan dari Modul 6 (route /api/mahasiswa/nim/:nim)
func DetailByNim(c fiber.Ctx) error {
	nim := c.Params("nim")

	mahasiswa, err := repository.AmbilPerNim(nim)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "Mahasiswa tidak ditemukan")
		}

		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   mahasiswa,
	})
}

func BuatMahasiswa(c fiber.Ctx) error {
	var permintaan PermintaanMahasiswa

	err := c.Bind().Body(&permintaan)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body tidak valid")
	}

	// Modul 8: validasi memakai tag validate pada PermintaanMahasiswa
	galat := validasi.Periksa(permintaan)
	if galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data yang dikirim tidak valid",
			"galat":  galat,
		})
	}

	aktif := true

	if permintaan.Aktif != nil {
		aktif = *permintaan.Aktif
	}

	mahasiswa := model.Mahasiswa{
		ProgramStudiID: permintaan.ProgramStudiID,
		Nim:            permintaan.Nim,
		Nama:           permintaan.Nama,
		Email:          permintaan.Email,
		Angkatan:       permintaan.Angkatan,
		Ipk:            permintaan.Ipk,
		Aktif:          aktif,
	}

	err = repository.Simpan(&mahasiswa)
	if err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "Gagal menyimpan data, periksa keunikan NIM dan email serta program_studi_id")
	}

	// Ambil ulang agar respons memuat data program studi
	baru, err := repository.AmbilPerId(mahasiswa.ID)
	if err == nil {
		mahasiswa = baru
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data mahasiswa berhasil dibuat",
		"data":   mahasiswa,
	})
}

func PerbaruiMahasiswa(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID harus berupa angka")
	}

	mahasiswa, err := repository.AmbilPerId(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Mahasiswa tidak ditemukan")
	}

	// Modul 10: PUT memakai struct khusus dengan semua field opsional
	var permintaan PermintaanPerbaruiMahasiswa

	err = c.Bind().Body(&permintaan)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body tidak valid")
	}

	galat := validasi.Periksa(permintaan)
	if galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data yang dikirim tidak valid",
			"galat":  galat,
		})
	}

	if permintaan.Nama != "" {
		mahasiswa.Nama = permintaan.Nama
	}

	if permintaan.Email != "" {
		mahasiswa.Email = permintaan.Email
	}

	if permintaan.Angkatan > 0 {
		mahasiswa.Angkatan = permintaan.Angkatan
	}

	if permintaan.Ipk > 0 {
		mahasiswa.Ipk = permintaan.Ipk
	}

	if permintaan.ProgramStudiID > 0 {
		mahasiswa.ProgramStudiID = permintaan.ProgramStudiID
	}

	if permintaan.Aktif != nil {
		mahasiswa.Aktif = *permintaan.Aktif
	}

	// Kosongkan asosiasi hasil Preload agar Save tidak menimpa program_studi_id
	mahasiswa.ProgramStudi = nil

	err = repository.Perbarui(&mahasiswa)
	if err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "Gagal memperbarui data")
	}

	// Ambil ulang agar respons memuat program studi terbaru
	terbaru, err := repository.AmbilPerId(uint(id))
	if err == nil {
		mahasiswa = terbaru
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data mahasiswa berhasil diperbarui",
		"data":   mahasiswa,
	})
}

func HapusMahasiswa(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID harus berupa angka")
	}

	mahasiswa, err := repository.AmbilPerId(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Mahasiswa tidak ditemukan")
	}

	err = repository.Hapus(&mahasiswa)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menghapus data")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data mahasiswa berhasil dihapus",
	})
}
