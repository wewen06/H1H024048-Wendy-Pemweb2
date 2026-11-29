package validasi

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var pemeriksa = validator.New()

type PesanGalat struct {
	Field string `json:"field"`
	Pesan string `json:"pesan"`
}

func init() {
	// Supaya nama field pada galat memakai nama JSON ("kata_sandi"),
	// bukan nama field struct Go ("KataSandi").
	pemeriksa.RegisterTagNameFunc(func(f reflect.StructField) string {
		nama := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if nama == "" || nama == "-" {
			return f.Name
		}
		return nama
	})
}

func Periksa(data any) []PesanGalat {
	err := pemeriksa.Struct(data)
	if err == nil {
		return nil
	}

	var galatValidasi validator.ValidationErrors
	if errors.As(err, &galatValidasi) == false {
		return []PesanGalat{{Field: "-", Pesan: "Data tidak dapat divalidasi"}}
	}

	daftar := []PesanGalat{}
	for _, item := range galatValidasi {
		daftar = append(daftar, PesanGalat{
			Field: item.Field(),
			Pesan: susunPesan(item),
		})
	}

	return daftar
}

func susunPesan(item validator.FieldError) string {
	switch item.Tag() {
	case "required":
		return "Field ini wajib diisi"
	case "email":
		return "Format email tidak valid"
	case "min":
		return "Nilai minimal adalah " + item.Param()
	case "max":
		return "Nilai maksimal adalah " + item.Param()
	case "gte":
		return "Nilai tidak boleh kurang dari " + item.Param()
	case "lte":
		return "Nilai tidak boleh lebih dari " + item.Param()
	case "nim":
		// dipakai pada Tugas 2
		return "NIM harus diawali huruf H diikuti angka"
	default:
		return "Nilai tidak memenuhi aturan " + item.Tag()
	}
}
