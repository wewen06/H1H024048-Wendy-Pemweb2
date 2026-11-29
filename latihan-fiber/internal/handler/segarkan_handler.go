package handler

import (
	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/auth"
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

func Segarkan(c fiber.Ctx) error {
	idPengguna, cocok := c.Locals("id_pengguna").(uint)
	if cocok == false {
		return fiber.NewError(fiber.StatusUnauthorized, "Identitas pengguna tidak ditemukan")
	}

	var pengguna model.Pengguna

	err := config.DB.First(&pengguna, idPengguna).Error
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Pengguna tidak ditemukan")
	}

	konf := config.Muat()

	tokenBaru, err := auth.TerbitkanToken(pengguna.ID, pengguna.Peran, konf.JwtSecret, konf.JwtTtlMenit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menerbitkan token")
	}

	// Token lama dicabut agar tidak ada dua token aktif sekaligus
	err = cabutTokenAktif(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mencabut token lama")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Token berhasil diperbarui",
		"data": fiber.Map{
			"token": tokenBaru,
			"tipe":  "Bearer",
		},
	})
}
