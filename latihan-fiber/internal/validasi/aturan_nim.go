package validasi

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

// Huruf H diikuti satu atau lebih angka, contoh: H1234567
var polaNim = regexp.MustCompile(`^H[0-9]+$`)

func init() {
	err := pemeriksa.RegisterValidation("nim", func(fl validator.FieldLevel) bool {
		return polaNim.MatchString(fl.Field().String())
	})
	if err != nil {
		panic("gagal mendaftarkan aturan nim: " + err.Error())
	}
}
