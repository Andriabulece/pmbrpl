package model

import (
	"errors"
	"fmt"
	"time"
)

// Jenis berkas yang wajib/opsional diunggah pelamar.
const (
	BerkasIjazahSMA    = "ijazah_sma"
	BerkasTNSMA        = "tn_sma"
	BerkasIjazahD3S1S2 = "ijazah_d3s1s2"
	BerkasTND3S1S2     = "tn_d3s1s2"
	BerkasIjazahAkmil  = "ijazah_akmil"
	BerkasTNAkmil      = "tn_ijazah_akmil"
	BerkasKTP          = "ktp"
	BerkasKK           = "kk"
	BerkasSK           = "sk"
	BerkasAkteLahir    = "akte_lahir"
	BerkasNPWP         = "npwp"
	BerkasPendukung    = "pendukung"
	BerkasBuktiBayar   = "bukti_bayar"
)

// JenisBerkasLabels memetakan kode jenis berkas ke label untuk UI/laporan.
var JenisBerkasLabels = map[string]string{
	BerkasIjazahSMA:    "Ijazah SMA",
	BerkasTNSMA:        "Transkrip Nilai SMA",
	BerkasIjazahD3S1S2: "Ijazah D3/S1/S2",
	BerkasTND3S1S2:     "Transkrip Nilai D3/S1/S2",
	BerkasIjazahAkmil:  "Ijazah Akmil",
	BerkasTNAkmil:      "Transkrip Nilai Akmil",
	BerkasKTP:          "KTP",
	BerkasKK:           "Kartu Keluarga",
	BerkasSK:           "Surat Keterangan",
	BerkasAkteLahir:    "Akte Lahir",
	BerkasNPWP:         "NPWP",
	BerkasPendukung:    "Berkas Pendukung",
	BerkasBuktiBayar:   "Bukti Pembayaran",
}

// BerkasStatus adalah status verifikasi sebuah berkas.
const (
	BerkasMenunggu = "menunggu"
	BerkasValid    = "valid"
	BerkasDitolak  = "ditolak"
)

// Berkas menyimpan metadata file yang diunggah. File fisik berada di disk
// (UPLOAD_DIR), bukan di dalam MySQL.
type Berkas struct {
	ID            int64      `db:"id" json:"id"`
	PendaftaranID int64      `db:"pendaftaran_id" json:"pendaftaran_id"`
	Jenis         string     `db:"jenis" json:"jenis"`
	NamaAsli      string     `db:"nama_asli" json:"nama_asli"`
	Path          string     `db:"path" json:"-"`
	MimeType      string     `db:"mime_type" json:"mime_type"`
	Ukuran        int64      `db:"ukuran" json:"ukuran"`
	Status        string     `db:"status" json:"status"`
	Catatan       string     `db:"catatan" json:"catatan,omitempty"`
	UploadedAt    time.Time  `db:"uploaded_at" json:"uploaded_at"`
	VerifiedBy    *int64     `db:"verified_by" json:"verified_by,omitempty"`
	VerifiedAt    *time.Time `db:"verified_at" json:"verified_at,omitempty"`
}

// IsValidJenisBerkas memeriksa kode jenis berkas.
func IsValidJenisBerkas(jenis string) bool {
	_, ok := JenisBerkasLabels[jenis]
	return ok
}

// BerkasWajib mengembalikan daftar berkas minimum agar pendaftaran bisa
// diajukan. Berkas lain bersifat opsional/tambahan.
func BerkasWajib() []string {
	return []string{BerkasKTP, BerkasKK, BerkasIjazahSMA, BerkasTNSMA, BerkasBuktiBayar}
}

// ValidateBerkas memvalidasi unggahan.
func ValidateBerkas(jenis, namaAsli string, ukuran int64, maxBytes int64) error {
	if !IsValidJenisBerkas(jenis) {
		return fmt.Errorf("jenis berkas tidak dikenal: %s", jenis)
	}
	if namaAsli == "" {
		return errors.New("nama file kosong")
	}
	if ukuran <= 0 {
		return errors.New("file kosong")
	}
	if maxBytes > 0 && ukuran > maxBytes {
		return fmt.Errorf("ukuran file melebihi batas %d MB", maxBytes/(1024*1024))
	}
	return nil
}
