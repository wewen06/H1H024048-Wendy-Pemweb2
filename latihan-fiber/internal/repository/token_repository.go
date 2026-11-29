package repository

import (
	"time"

	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

func CabutToken(jti string, kedaluwarsa time.Time) error {
	catatan := model.TokenDaftarHitam{
		Jti:             jti,
		KedaluwarsaPada: kedaluwarsa,
	}

	return config.DB.Create(&catatan).Error
}

func TokenDicabut(jti string) bool {
	var jumlah int64

	config.DB.Model(&model.TokenDaftarHitam{}).Where("jti = ?", jti).Count(&jumlah)

	return jumlah > 0
}

// BersihkanTokenKedaluwarsa menghapus catatan yang tokennya sudah kedaluwarsa.
// Opsional: panggil dari main.go saat server mulai.
func BersihkanTokenKedaluwarsa() {
	config.DB.Where("kedaluwarsa_pada < ?", time.Now()).Delete(&model.TokenDaftarHitam{})
}
