package model

import (
	"strings"
	"testing"
	"time"
)

func validPendaftaran(t *testing.T) *Pendaftaran {
	return &Pendaftaran{
		ProdiID:            1,
		NamaLengkap:        "Budi",
		NamaIbuKandung:     "Siti",
		TempatLahir:        "Bandung",
		TanggalLahir:       mustDate(t),
		JenisKelamin:       "L",
		Agama:              "Islam",
		NIK:                "3201234567890001",
		Alamat:             "Jl. Merdeka 1",
		RT:                 "001",
		RW:                 "002",
		DesaKelurahan:      "Cibiru",
		Kecamatan:          "Cibiru",
		KabupatenKota:      "Bandung",
		Provinsi:           "Jawa Barat",
		NoWA:               "081234567890",
		AlamatEmail:        "budi@example.com",
		PendidikanTerakhir: "SMA",
		TahunLulusSMA:      2020,
	}
}

func TestPendaftaranValidateOK(t *testing.T) {
	if err := validPendaftaran(t).Validate(); err != nil {
		t.Fatalf("data valid ditolak: %v", err)
	}
}

func TestPendaftaranValidateRejectsBadNIK(t *testing.T) {
	p := validPendaftaran(t)
	p.NIK = "123"
	err := p.Validate()
	if err == nil || !strings.Contains(err.Error(), "nik_noktp") {
		t.Fatalf("NIK tidak valid harus ditolak, err=%v", err)
	}
}

func TestPendaftaranValidateRequiresProdi(t *testing.T) {
	p := validPendaftaran(t)
	p.ProdiID = 0
	if err := p.Validate(); err == nil {
		t.Fatal("prodi kosong harus ditolak")
	}
}

func TestPendaftaranRequestParse(t *testing.T) {
	req := PendaftaranRequest{
		ProdiCode:    "IP",
		NamaLengkap:  "  Budi  ",
		TanggalLahir: "2000-05-17",
	}
	data, err := req.Parse(3)
	if err != nil {
		t.Fatalf("parse gagal: %v", err)
	}
	if data.ProdiID != 3 || data.NamaLengkap != "Budi" {
		t.Fatalf("hasil parse tidak sesuai: %+v", data)
	}

	req.TanggalLahir = "17-05-2000"
	if _, err := req.Parse(3); err == nil {
		t.Fatal("format tanggal salah harus ditolak")
	}
}

func TestBerkasValidation(t *testing.T) {
	if err := ValidateBerkas("ktp", "ktp.pdf", 1024, 5*1024*1024); err != nil {
		t.Fatalf("berkas valid ditolak: %v", err)
	}
	if err := ValidateBerkas("tidak_ada", "a.pdf", 1024, 5*1024*1024); err == nil {
		t.Fatal("jenis berkas tak dikenal harus ditolak")
	}
	if err := ValidateBerkas("ktp", "ktp.pdf", 6*1024*1024, 5*1024*1024); err == nil {
		t.Fatal("file terlalu besar harus ditolak")
	}
}

func TestBerkasWajibSemuaDikenal(t *testing.T) {
	for _, jenis := range BerkasWajib() {
		if !IsValidJenisBerkas(jenis) {
			t.Errorf("berkas wajib %q tidak ada di daftar jenis", jenis)
		}
	}
}

func mustDate(t *testing.T) (d time.Time) {
	t.Helper()
	parsed, err := time.Parse("2006-01-02", "2000-05-17")
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
