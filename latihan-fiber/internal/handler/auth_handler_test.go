package handler_test

import (
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/handler"
)

func TestRegistrasiValidasiGagal(t *testing.T) {
	app := fiber.New()
	app.Post("/api/auth/registrasi", handler.Registrasi)

	status, badan := kirim(t, app, "POST", "/api/auth/registrasi",
		`{"nama":"Wendy","email":"salah","kata_sandi":"123"}`)

	if status != 422 {
		t.Errorf("status yang diharapkan 422, diperoleh %d", status)
	}

	// Nama field pada galat memakai nama JSON, bukan nama field struct Go
	if !strings.Contains(badan, `"field":"kata_sandi"`) {
		t.Errorf("galat harus menyebut field kata_sandi: %s", badan)
	}
}

func TestLoginBodyKosongDitolak(t *testing.T) {
	app := fiber.New()
	app.Post("/api/auth/login", handler.Login)

	status, _ := kirim(t, app, "POST", "/api/auth/login", `{}`)

	if status != 422 {
		t.Errorf("status yang diharapkan 422, diperoleh %d", status)
	}
}

func TestLoginBodyBukanJson(t *testing.T) {
	app := fiber.New()
	app.Post("/api/auth/login", handler.Login)

	status, _ := kirim(t, app, "POST", "/api/auth/login", "bukan json")

	if status != 400 {
		t.Errorf("status yang diharapkan 400, diperoleh %d", status)
	}
}
