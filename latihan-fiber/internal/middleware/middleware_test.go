package middleware_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/auth"
	"latihan-fiber-api/internal/middleware"
)

func statusDari(t *testing.T, app *fiber.App, alamat string, header string) int {
	t.Helper()

	permintaan := httptest.NewRequest("GET", alamat, nil)
	if header != "" {
		permintaan.Header.Set("Authorization", header)
	}

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}
	defer respons.Body.Close()

	return respons.StatusCode
}

func TestAutentikasiMenolakPermintaanTidakSah(t *testing.T) {
	app := fiber.New()
	app.Get("/terlindungi", middleware.Autentikasi(), func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	tokenSecretSalah, err := auth.TerbitkanToken(1, "admin", "rahasia-lain-yang-salah", 60)
	if err != nil {
		t.Fatal(err)
	}

	kasus := []struct {
		nama   string
		header string
	}{
		{"tanpa header", ""},
		{"skema bukan Bearer", "Token abc"},
		{"tanpa nilai token", "Bearer"},
		{"token asal-asalan", "Bearer abc.def.ghi"},
		{"token ditandatangani secret lain", "Bearer " + tokenSecretSalah},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			status := statusDari(t, app, "/terlindungi", k.header)

			if status != 401 {
				t.Errorf("status yang diharapkan 401, diperoleh %d", status)
			}
		})
	}
}

func TestHanyaPeran(t *testing.T) {
	kasus := []struct {
		nama      string
		peran     string
		diizinkan []string
		harapan   int
	}{
		{"mahasiswa ditolak", "mahasiswa", []string{"admin", "dosen"}, 403},
		{"dosen diizinkan", "dosen", []string{"admin", "dosen"}, 200},
		{"admin diizinkan", "admin", []string{"admin"}, 200},
		{"dosen ditolak pada rute admin", "dosen", []string{"admin"}, 403},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			app := fiber.New()
			app.Get("/uji",
				func(c fiber.Ctx) error {
					c.Locals("peran", k.peran)
					return c.Next()
				},
				middleware.HanyaPeran(k.diizinkan...),
				func(c fiber.Ctx) error {
					return c.SendString("ok")
				},
			)

			status := statusDari(t, app, "/uji", "")

			if status != k.harapan {
				t.Errorf("status yang diharapkan %d, diperoleh %d", k.harapan, status)
			}
		})
	}
}

func TestWaktuProsesMenambahHeader(t *testing.T) {
	app := fiber.New()
	app.Use(middleware.WaktuProses())
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	permintaan := httptest.NewRequest("GET", "/", nil)

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}
	defer respons.Body.Close()

	if respons.Header.Get("X-Waktu-Proses-Ms") == "" {
		t.Error("header X-Waktu-Proses-Ms seharusnya ada")
	}
}
