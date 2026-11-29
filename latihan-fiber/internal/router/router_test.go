package router_test

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/router"
)

func appUji() *fiber.App {
	app := fiber.New()
	router.Daftarkan(app)

	return app
}

func TestRuteStatusPublik(t *testing.T) {
	respons, err := appUji().Test(httptest.NewRequest("GET", "/api/status", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer respons.Body.Close()

	badan, _ := io.ReadAll(respons.Body)

	if respons.StatusCode != 200 {
		t.Errorf("status yang diharapkan 200, diperoleh %d", respons.StatusCode)
	}

	if !strings.Contains(string(badan), "API Fiber aktif") {
		t.Errorf("isi respons tidak sesuai: %s", badan)
	}
}

func TestRuteTerlindungiTanpaTokenDitolak(t *testing.T) {
	kasus := []struct {
		metode string
		alamat string
	}{
		{"GET", "/api/mahasiswa"},
		{"GET", "/api/mahasiswa/1"},
		{"POST", "/api/mahasiswa"},
		{"DELETE", "/api/mahasiswa/1"},
		{"GET", "/api/auth/profil"},
		{"POST", "/api/auth/logout"},
	}

	app := appUji()

	for _, k := range kasus {
		t.Run(k.metode+" "+k.alamat, func(t *testing.T) {
			respons, err := app.Test(httptest.NewRequest(k.metode, k.alamat, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer respons.Body.Close()

			if respons.StatusCode != 401 {
				t.Errorf("status yang diharapkan 401, diperoleh %d", respons.StatusCode)
			}
		})
	}
}
