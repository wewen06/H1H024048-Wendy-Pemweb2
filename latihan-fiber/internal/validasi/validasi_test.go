package validasi_test

import (
	"testing"

	"latihan-fiber-api/internal/validasi"
)

type contohNim struct {
	Nim string `json:"nim" validate:"required,nim"`
}

type contohAkun struct {
	Email     string `json:"email" validate:"required,email"`
	KataSandi string `json:"kata_sandi" validate:"required,min=8"`
}

func TestAturanNimValid(t *testing.T) {
	galat := validasi.Periksa(contohNim{Nim: "H1234567"})

	if len(galat) != 0 {
		t.Errorf("NIM valid seharusnya lolos, diperoleh %v", galat)
	}
}

func TestAturanNimTidakValid(t *testing.T) {
	galat := validasi.Periksa(contohNim{Nim: "A123"})

	if len(galat) != 1 {
		t.Fatalf("diharapkan 1 galat, diperoleh %d", len(galat))
	}

	if galat[0].Field != "nim" {
		t.Errorf("field yang diharapkan nim, diperoleh %s", galat[0].Field)
	}

	if galat[0].Pesan != "NIM harus diawali huruf H diikuti angka" {
		t.Errorf("pesan tidak sesuai: %s", galat[0].Pesan)
	}
}

func TestFieldWajibKosong(t *testing.T) {
	galat := validasi.Periksa(contohNim{})

	if len(galat) != 1 || galat[0].Pesan != "Field ini wajib diisi" {
		t.Errorf("galat required tidak sesuai: %v", galat)
	}
}

func TestNamaFieldMemakaiNamaJson(t *testing.T) {
	galat := validasi.Periksa(contohAkun{Email: "salah", KataSandi: "123"})

	if len(galat) != 2 {
		t.Fatalf("diharapkan 2 galat, diperoleh %d", len(galat))
	}

	if galat[0].Field != "email" || galat[1].Field != "kata_sandi" {
		t.Errorf("nama field harus mengikuti tag json: %v", galat)
	}
}
