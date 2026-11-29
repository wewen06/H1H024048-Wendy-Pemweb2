package model

import "time"

// TokenDaftarHitam menyimpan jti token yang sudah dicabut (logout).
// Baris boleh dihapus setelah KedaluwarsaPada lewat, karena token tersebut
// memang sudah tidak valid dengan sendirinya.
type TokenDaftarHitam struct {
	ID              uint      `gorm:"primaryKey"`
	Jti             string    `gorm:"size:64;uniqueIndex"`
	KedaluwarsaPada time.Time `gorm:"index"`
	CreatedAt       time.Time
}
