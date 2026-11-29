package main

import (
	"errors"
	"log"
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/middleware"
	"latihan-fiber-api/internal/router"
)

func main() {
	konf := config.Muat()

	// Modul 7: koneksi basis data, migrasi, dan data awal
	config.HubungkanBasisData(konf)
	config.Migrasi()
	config.DataAwal()

	app := fiber.New(fiber.Config{
		AppName:      konf.NamaAplikasi,
		ErrorHandler: penanganGalat,
	})

	// Modul 10: origin CORS dibaca dari CORS_ORIGINS (dipisah koma).
	// Bila kosong, dipakai origin pengembangan Vite.
	asalDiizinkan := []string{"http://localhost:5173", "http://127.0.0.1:5173"}

	daftarAsal := os.Getenv("CORS_ORIGINS")
	if daftarAsal != "" {
		asalDiizinkan = strings.Split(daftarAsal, ",")
	}

	// Modul 9: CORS harus paling awal agar preflight OPTIONS terjawab
	// sebelum middleware lain (terutama Autentikasi) dijalankan.
	app.Use(cors.New(cors.Config{
		AllowOrigins: asalDiizinkan,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		// Agar header ini bisa dibaca JavaScript (bukan hanya terlihat di tab Network)
		ExposeHeaders: []string{"X-Waktu-Proses-Ms", "X-Request-Id"},
	}))

	app.Use(requestid.New())
	app.Use(logger.New())
	app.Use(recoverer.New())
	app.Use(middleware.WaktuProses())

	router.Daftarkan(app)

	// Penangkap 404: harus paling akhir, tepat sebelum Listen
	app.Use(func(c fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Endpoint tidak tersedia",
		})
	})

	log.Fatal(app.Listen(":" + konf.Port))
}

// penanganGalat memastikan SEMUA galat berbentuk {"sukses": false, "pesan": "..."}
// sama seperti respons validasi. Detail teknis hanya masuk ke log server.
func penanganGalat(c fiber.Ctx, err error) error {
	kode := fiber.StatusInternalServerError
	pesan := "Terjadi kesalahan pada server"

	var galatFiber *fiber.Error
	if errors.As(err, &galatFiber) {
		kode = galatFiber.Code
		pesan = galatFiber.Message
	}

	if kode == fiber.StatusInternalServerError {
		log.Println("Galat internal:", err.Error())
	}

	return c.Status(kode).JSON(fiber.Map{
		"sukses": false,
		"pesan":  pesan,
	})
}
