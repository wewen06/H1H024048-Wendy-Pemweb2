package auth_test

import (
	"testing"

	"latihan-fiber-api/internal/auth"
)

const rahasiaUji = "rahasia-untuk-pengujian"

func TestTokenBisaDiterbitkanDanDiperiksa(t *testing.T) {
	token, err := auth.TerbitkanToken(7, "dosen", rahasiaUji, 60)
	if err != nil {
		t.Fatal(err)
	}

	klaim, err := auth.PeriksaToken(token, rahasiaUji)
	if err != nil {
		t.Fatalf("token seharusnya valid: %v", err)
	}

	if klaim.Subject != "7" {
		t.Errorf("subject yang diharapkan 7, diperoleh %s", klaim.Subject)
	}

	if klaim.Peran != "dosen" {
		t.Errorf("peran yang diharapkan dosen, diperoleh %s", klaim.Peran)
	}

	if klaim.ID == "" {
		t.Error("jti tidak boleh kosong")
	}
}

func TestTokenSecretSalahDitolak(t *testing.T) {
	token, err := auth.TerbitkanToken(1, "admin", rahasiaUji, 60)
	if err != nil {
		t.Fatal(err)
	}

	_, err = auth.PeriksaToken(token, "secret-yang-salah")
	if err == nil {
		t.Error("token dengan secret salah seharusnya ditolak")
	}
}

func TestTokenKedaluwarsaDitolak(t *testing.T) {
	// TTL negatif: token langsung berstatus kedaluwarsa
	token, err := auth.TerbitkanToken(1, "admin", rahasiaUji, -5)
	if err != nil {
		t.Fatal(err)
	}

	_, err = auth.PeriksaToken(token, rahasiaUji)
	if err == nil {
		t.Error("token kedaluwarsa seharusnya ditolak")
	}
}

func TestJtiSetiapTokenUnik(t *testing.T) {
	token1, _ := auth.TerbitkanToken(1, "admin", rahasiaUji, 60)
	token2, _ := auth.TerbitkanToken(1, "admin", rahasiaUji, 60)

	klaim1, err := auth.PeriksaToken(token1, rahasiaUji)
	if err != nil {
		t.Fatal(err)
	}

	klaim2, err := auth.PeriksaToken(token2, rahasiaUji)
	if err != nil {
		t.Fatal(err)
	}

	if klaim1.ID == klaim2.ID {
		t.Error("jti dua token berbeda seharusnya unik")
	}
}
