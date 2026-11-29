package config

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

var DB *gorm.DB

func HubungkanBasisData(konf Konfigurasi) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		konf.DbUser,
		konf.DbSandi,
		konf.DbHost,
		konf.DbPort,
		konf.DbNama,
	)

	// Pengembangan: tampilkan semua SQL. Produksi: hanya peringatan dan galat,
	// agar log tidak membengkak dan tidak memuat data pengguna.
	tingkatLog := gormLogger.Info
	if konf.Lingkungan == "production" {
		tingkatLog = gormLogger.Warn
	}

	koneksi, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormLogger.Default.LogMode(tingkatLog),
	})
	if err != nil {
		log.Fatal("Gagal terhubung ke basis data: ", err)
	}

	DB = koneksi

	log.Println("Koneksi basis data berhasil")
}
