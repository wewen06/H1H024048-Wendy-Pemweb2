package handler_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/handler"
)

// kirim mengirim request ke app uji lalu mengembalikan status dan isi body.
// Bila isi tidak kosong, Content-Type otomatis application/json.
func kirim(t *testing.T, app *fiber.App, metode string, alamat string, isi string) (int, string) {
	t.Helper()

	var permintaan *http.Request

	if isi == "" {
		permintaan = httptest.NewRequest(metode, alamat, nil)
	} else {
		permintaan = httptest.NewRequest(metode, alamat, strings.NewReader(isi))
		permintaan.Header.Set("Content-Type", "application/json")
	}

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}
	defer respons.Body.Close()

	badan, err := io.ReadAll(respons.Body)
	if err != nil {
		t.Fatal(err)
	}

	return respons.StatusCode, string(badan)
}

func TestStatusEndpoint(t *testing.T) {
	app := fiber.New()
	app.Get("/api/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"sukses": true})
	})

	status, badan := kirim(t, app, "GET", "/api/status", "")

	if status != 200 {
		t.Errorf("status yang diharapkan 200, diperoleh %d", status)
	}

	if !strings.Contains(badan, `"sukses":true`) {
		t.Errorf("isi respons tidak sesuai: %s", badan)
	}
}

func TestIdBukanAngkaDitolak(t *testing.T) {
	app := fiber.New()
	app.Get("/api/mahasiswa/:id", handler.DetailMahasiswa)
	app.Put("/api/mahasiswa/:id", handler.PerbaruiMahasiswa)
	app.Delete("/api/mahasiswa/:id", handler.HapusMahasiswa)

	kasus := []struct {
		nama   string
		metode string
	}{
		{"detail", "GET"},
		{"perbarui", "PUT"},
		{"hapus", "DELETE"},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			status, _ := kirim(t, app, k.metode, "/api/mahasiswa/abc", "")

			if status != 400 {
				t.Errorf("status yang diharapkan 400, diperoleh %d", status)
			}
		})
	}
}

func TestDaftarMahasiswaParameterTidakValid(t *testing.T) {
	app := fiber.New()
	app.Get("/api/mahasiswa", handler.DaftarMahasiswa)

	kasus := []struct {
		nama   string
		alamat string
	}{
		{"angkatan bukan angka", "/api/mahasiswa?angkatan=abc"},
		{"urut tidak dikenal", "/api/mahasiswa?urut=salah"},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			status, _ := kirim(t, app, "GET", k.alamat, "")

			if status != 400 {
				t.Errorf("status yang diharapkan 400, diperoleh %d", status)
			}
		})
	}
}

func TestBuatMahasiswaValidasiGagal(t *testing.T) {
	app := fiber.New()
	app.Post("/api/mahasiswa", handler.BuatMahasiswa)

	kasus := []struct {
		nama string
		isi  string
	}{
		{"field wajib kosong", `{"nama":"Ab"}`},
		{"email tidak valid", `{"program_studi_id":1,"nim":"H1A125010","nama":"Gita Permata","email":"bukan-email","angkatan":2025,"ipk":3.7}`},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			status, badan := kirim(t, app, "POST", "/api/mahasiswa", k.isi)

			if status != 422 {
				t.Errorf("status yang diharapkan 422, diperoleh %d", status)
			}

			if !strings.Contains(badan, `"galat"`) {
				t.Errorf("respons harus memuat daftar galat: %s", badan)
			}
		})
	}
}

func TestBuatMahasiswaBodyBukanJson(t *testing.T) {
	app := fiber.New()
	app.Post("/api/mahasiswa", handler.BuatMahasiswa)

	status, _ := kirim(t, app, "POST", "/api/mahasiswa", "{rusak")

	if status != 400 {
		t.Errorf("status yang diharapkan 400, diperoleh %d", status)
	}
}
