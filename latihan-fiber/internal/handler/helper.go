package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

// bacaPaginasi membaca ?halaman= dan ?per_halaman= lalu menormalkan nilainya.
func bacaPaginasi(c fiber.Ctx) (int, int) {
	halaman, _ := strconv.Atoi(c.Query("halaman", "1"))
	perHalaman, _ := strconv.Atoi(c.Query("per_halaman", "10"))

	if halaman < 1 {
		halaman = 1
	}

	if perHalaman < 1 || perHalaman > 100 {
		perHalaman = 10
	}

	return halaman, perHalaman
}

// hitungTotalHalaman membulatkan ke atas total / perHalaman.
func hitungTotalHalaman(total int64, perHalaman int) int {
	totalHalaman := int(total) / perHalaman

	if int(total)%perHalaman != 0 {
		totalHalaman = totalHalaman + 1
	}

	return totalHalaman
}
