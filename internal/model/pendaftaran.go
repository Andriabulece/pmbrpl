package model

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Status pendaftaran.
const (
	StatusDraft        = "draft"
	StatusDiajukan     = "diajukan"
	StatusDiverifikasi = "diverifikasi"
	StatusDiterima     = "diterima"
	StatusDitolak      = "ditolak"
)

// Pendaftaran adalah data formulir mahasiswa baru.
type Pendaftaran struct {
	ID                 int64     `db:"id" json:"id"`
	UserID             int64     `db:"user_id" json:"user_id"`
	ProdiID            int64     `db:"prodi_id" json:"prodi_id"`
	ProdiCode          string    `db:"prodi_code" json:"prodi_code"`
	NamaLengkap        string    `db:"nama_lengkap" json:"nama_lengkap"`
	NamaIbuKandung     string    `db:"nama_ibu_kandung" json:"nama_ibu_kandung"`
	TempatLahir        string    `db:"tempat_lahir" json:"tempat_lahir"`
	TanggalLahir       time.Time `db:"tanggal_lahir" json:"tanggal_lahir"`
	JenisKelamin       string    `db:"jenis_kelamin" json:"jenis_kelamin"`
	Agama              string    `db:"agama" json:"agama"`
	NIK                string    `db:"nik_noktp" json:"nik_noktp"`
	Alamat             string    `db:"alamat" json:"alamat"`
	RT                 string    `db:"rt" json:"rt"`
	RW                 string    `db:"rw" json:"rw"`
	DesaKelurahan      string    `db:"desa_kelurahan" json:"desa_kelurahan"`
	Kecamatan          string    `db:"kecamatan" json:"kecamatan"`
	KabupatenKota      string    `db:"kabupaten_kota" json:"kabupaten_kota"`
	Provinsi           string    `db:"provinsi" json:"provinsi"`
	NoWA               string    `db:"no_wa" json:"no_wa"`
	NoNPWP             string    `db:"no_npwp" json:"no_npwp"`
	AlamatEmail        string    `db:"alamat_email" json:"alamat_email"`
	PendidikanTerakhir string    `db:"pendidikan_terakhir" json:"pendidikan_terakhir"`
	TahunLulusSMA      int       `db:"tahun_lulus_sma" json:"tahun_lulus_sma"`
	Status             string    `db:"status" json:"status"`
	CatatanStatus      string    `db:"catatan_status" json:"catatan_status,omitempty"`
	CreatedAt          time.Time `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time `db:"updated_at" json:"updated_at"`
}

// PendaftaranRequest adalah payload formulir dari mahasiswa. Tanggal dikirim
// sebagai string YYYY-MM-DD dan prodi memakai kode (IP, HI, MIP, MHI, S3IP).
type PendaftaranRequest struct {
	ProdiCode          string `json:"prodi_code"`
	NamaLengkap        string `json:"nama_lengkap"`
	NamaIbuKandung     string `json:"nama_ibu_kandung"`
	TempatLahir        string `json:"tempat_lahir"`
	TanggalLahir       string `json:"tanggal_lahir"`
	JenisKelamin       string `json:"jenis_kelamin"`
	Agama              string `json:"agama"`
	NIK                string `json:"nik_noktp"`
	Alamat             string `json:"alamat"`
	RT                 string `json:"rt"`
	RW                 string `json:"rw"`
	DesaKelurahan      string `json:"desa_kelurahan"`
	Kecamatan          string `json:"kecamatan"`
	KabupatenKota      string `json:"kabupaten_kota"`
	Provinsi           string `json:"provinsi"`
	NoWA               string `json:"no_wa"`
	NoNPWP             string `json:"no_npwp"`
	AlamatEmail        string `json:"alamat_email"`
	PendidikanTerakhir string `json:"pendidikan_terakhir"`
	TahunLulusSMA      int    `json:"tahun_lulus_sma"`
}

// Parse mengubah payload menjadi model Pendaftaran.
func (r PendaftaranRequest) Parse(prodiID int64) (*Pendaftaran, error) {
	tanggal, err := time.Parse("2006-01-02", r.TanggalLahir)
	if err != nil {
		return nil, errors.New("tanggal_lahir harus berformat YYYY-MM-DD")
	}
	return &Pendaftaran{
		ProdiID:            prodiID,
		NamaLengkap:        strings.TrimSpace(r.NamaLengkap),
		NamaIbuKandung:     strings.TrimSpace(r.NamaIbuKandung),
		TempatLahir:        strings.TrimSpace(r.TempatLahir),
		TanggalLahir:       tanggal,
		JenisKelamin:       r.JenisKelamin,
		Agama:              strings.TrimSpace(r.Agama),
		NIK:                strings.TrimSpace(r.NIK),
		Alamat:             strings.TrimSpace(r.Alamat),
		RT:                 strings.TrimSpace(r.RT),
		RW:                 strings.TrimSpace(r.RW),
		DesaKelurahan:      strings.TrimSpace(r.DesaKelurahan),
		Kecamatan:          strings.TrimSpace(r.Kecamatan),
		KabupatenKota:      strings.TrimSpace(r.KabupatenKota),
		Provinsi:           strings.TrimSpace(r.Provinsi),
		NoWA:               strings.TrimSpace(r.NoWA),
		NoNPWP:             strings.TrimSpace(r.NoNPWP),
		AlamatEmail:        strings.TrimSpace(r.AlamatEmail),
		PendidikanTerakhir: strings.TrimSpace(r.PendidikanTerakhir),
		TahunLulusSMA:      r.TahunLulusSMA,
	}, nil
}

var (
	nikPattern = regexp.MustCompile(`^\d{16}$`)
	waPattern  = regexp.MustCompile(`^\+?\d{8,15}$`)
)

// Validate memeriksa data formulir. Dipakai saat create/update dan saat
// mahasiswa mengajukan pendaftaran.
func (p *Pendaftaran) Validate() error {
	var errs []error
	required := map[string]string{
		"nama_lengkap":        p.NamaLengkap,
		"nama_ibu_kandung":    p.NamaIbuKandung,
		"tempat_lahir":        p.TempatLahir,
		"agama":               p.Agama,
		"alamat":              p.Alamat,
		"rt":                  p.RT,
		"rw":                  p.RW,
		"desa_kelurahan":      p.DesaKelurahan,
		"kecamatan":           p.Kecamatan,
		"kabupaten_kota":      p.KabupatenKota,
		"provinsi":            p.Provinsi,
		"no_wa":               p.NoWA,
		"alamat_email":        p.AlamatEmail,
		"pendidikan_terakhir": p.PendidikanTerakhir,
	}
	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			errs = append(errs, fmt.Errorf("%s wajib diisi", field))
		}
	}

	if p.ProdiID == 0 {
		errs = append(errs, errors.New("program_studi wajib dipilih"))
	}
	if p.TanggalLahir.IsZero() {
		errs = append(errs, errors.New("tanggal_lahir wajib diisi"))
	}
	if p.JenisKelamin != "L" && p.JenisKelamin != "P" {
		errs = append(errs, errors.New("jenis_kelamin harus L atau P"))
	}
	if !nikPattern.MatchString(p.NIK) {
		errs = append(errs, errors.New("nik_noktp harus 16 digit angka"))
	}
	if !waPattern.MatchString(strings.ReplaceAll(p.NoWA, " ", "")) {
		errs = append(errs, errors.New("no_wa tidak valid"))
	}
	if p.TahunLulusSMA < 1980 || p.TahunLulusSMA > time.Now().Year()+1 {
		errs = append(errs, errors.New("tahun_lulus_sma tidak valid"))
	}
	return errors.Join(errs...)
}

// Assesmen adalah penilaian yang diinput oleh penilai (dosen/ka_prodi).
type Assesmen struct {
	ID            int64     `db:"id" json:"id"`
	PendaftaranID int64     `db:"pendaftaran_id" json:"pendaftaran_id"`
	NamaAssesmen  string    `db:"nama_assesmen" json:"nama_assesmen"`
	Nilai         float64   `db:"nilai" json:"nilai"`
	Catatan       string    `db:"catatan" json:"catatan,omitempty"`
	DinilaiOleh   int64     `db:"dinilai_oleh" json:"dinilai_oleh"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

// AssesmenRequest adalah payload input asesmen.
type AssesmenRequest struct {
	NamaAssesmen string  `json:"nama_assesmen"`
	Nilai        float64 `json:"nilai"`
	Catatan      string  `json:"catatan"`
}

// Validate memeriksa payload asesmen.
func (a *AssesmenRequest) Validate() error {
	if strings.TrimSpace(a.NamaAssesmen) == "" {
		return errors.New("nama_assesmen wajib diisi")
	}
	if a.Nilai < 0 || a.Nilai > 100 {
		return errors.New("nilai harus antara 0 dan 100")
	}
	return nil
}

// PengalamanKerja adalah riwayat pekerjaan pelamar.
type PengalamanKerja struct {
	ID             int64     `db:"id" json:"id"`
	PendaftaranID  int64     `db:"pendaftaran_id" json:"pendaftaran_id"`
	NamaPerusahaan string    `db:"nama_perusahaan" json:"nama_perusahaan"`
	Posisi         string    `db:"posisi" json:"posisi"`
	TahunMulai     int       `db:"tahun_mulai" json:"tahun_mulai"`
	TahunSelesai   int       `db:"tahun_selesai" json:"tahun_selesai"`
	Keterangan     string    `db:"keterangan" json:"keterangan,omitempty"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}

// Validate memeriksa payload pengalaman kerja.
func (p *PengalamanKerja) Validate() error {
	var errs []error
	if strings.TrimSpace(p.NamaPerusahaan) == "" {
		errs = append(errs, errors.New("nama_perusahaan wajib diisi"))
	}
	currentYear := time.Now().Year()
	if p.TahunMulai < 1970 || p.TahunMulai > currentYear+1 {
		errs = append(errs, errors.New("tahun_mulai tidak valid"))
	}
	// 0 berarti masih bekerja.
	if p.TahunSelesai != 0 {
		if p.TahunSelesai < p.TahunMulai || p.TahunSelesai > currentYear+1 {
			errs = append(errs, errors.New("tahun_selesai tidak valid"))
		}
	}
	return errors.Join(errs...)
}
