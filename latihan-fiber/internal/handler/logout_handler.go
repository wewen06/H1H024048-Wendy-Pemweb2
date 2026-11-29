package handler

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/repository"
)

// cabutTokenAktif memasukkan token pada request ini ke daftar hitam.
// Data jti dan masa berlaku diisi oleh middleware Autentikasi.
func cabutTokenAktif(c fiber.Ctx) error {
	jti, cocokJti := c.Locals("jti").(string)
	kedaluwarsa, cocokWaktu := c.Locals("token_kedaluwarsa").(time.Time)

	if cocokJti == false || cocokWaktu == false {
		return errors.New("data token tidak tersedia")
	}

	return repository.CabutToken(jti, kedaluwarsa)
}

func Logout(c fiber.Ctx) error {
	err := cabutTokenAktif(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mencabut token")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Logout berhasil, token sudah dicabut",
	})
}
