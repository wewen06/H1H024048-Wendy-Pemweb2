package router

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	"latihan-fiber-api/internal/handler"
	"latihan-fiber-api/internal/middleware"
)

func Daftarkan(app *fiber.App) {
	api := app.Group("/api")

	// Batas laju login: maksimal 10 percobaan per menit per alamat IP.
	// Di belakang Nginx, IP asli klien dibaca dari header X-Real-IP.
	pembatasLogin := limiter.New(limiter.Config{
		Max:        10,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c fiber.Ctx) string {
			return c.Get("X-Real-IP", c.IP())
		},
		LimitReached: func(c fiber.Ctx) error {
			return fiber.NewError(fiber.StatusTooManyRequests, "Terlalu banyak percobaan login, coba lagi sebentar lagi")
		},
	})

	// ---------- Rute publik (harus didaftarkan SEBELUM group terlindungi) ----------
	api.Get("/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"sukses": true,
			"pesan":  "API Fiber aktif",
		})
	})

	api.Post("/auth/registrasi", handler.Registrasi)
	api.Post("/auth/login", pembatasLogin, handler.Login)

	// ---------- Rute terlindungi: wajib membawa token Bearer ----------
	terlindungi := api.Group("", middleware.Autentikasi())

	terlindungi.Get("/auth/profil", handler.Profil)
	terlindungi.Post("/auth/logout", handler.Logout)
	terlindungi.Post("/auth/segarkan", handler.Segarkan)

	mahasiswa := terlindungi.Group("/mahasiswa")

	// Semua pengguna yang sudah login boleh membaca
	mahasiswa.Get("/", handler.DaftarMahasiswa)
	// Route statis /nim/:nim harus didaftarkan sebelum /:id
	mahasiswa.Get("/nim/:nim", handler.DetailByNim)
	mahasiswa.Get("/:id", handler.DetailMahasiswa)

	// Middleware peran ditaruh SEBELUM handler agar benar-benar dijalankan
	mahasiswa.Post("/", middleware.HanyaPeran("admin", "dosen"), handler.BuatMahasiswa)
	mahasiswa.Put("/:id", middleware.HanyaPeran("admin", "dosen"), handler.PerbaruiMahasiswa)
	mahasiswa.Delete("/:id", middleware.HanyaPeran("admin"), handler.HapusMahasiswa)
}
