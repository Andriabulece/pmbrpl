package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/rpl/rpl-web/internal/model"
)

// PendaftaranRepository menyimpan operasi data pendaftaran beserta anak-anaknya.
type PendaftaranRepository struct {
	db *sqlx.DB
}

// NewPendaftaranRepository membuat repository pendaftaran.
func NewPendaftaranRepository(db *sqlx.DB) *PendaftaranRepository {
	return &PendaftaranRepository{db: db}
}

// PendaftaranFilter dipakai untuk daftar pendaftaran dengan cakupan akses.
type PendaftaranFilter struct {
	ProdiID *int64
	UserID  *int64
	Status  string
	Search  string
	Limit   int
	Offset  int
}

const pendaftaranSelect = `
	SELECT p.*, ps.code AS prodi_code
	FROM pendaftaran p
	JOIN program_studi ps ON ps.id = p.prodi_id`

func (r *PendaftaranRepository) Create(ctx context.Context, p *model.Pendaftaran) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO pendaftaran (
			user_id, prodi_id, nama_lengkap, nama_ibu_kandung, tempat_lahir,
			tanggal_lahir, jenis_kelamin, agama, nik_noktp, alamat, rt, rw,
			desa_kelurahan, kecamatan, kabupaten_kota, provinsi, no_wa,
			no_npwp, alamat_email, pendidikan_terakhir, tahun_lulus_sma, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.UserID, p.ProdiID, p.NamaLengkap, p.NamaIbuKandung, p.TempatLahir,
		p.TanggalLahir, p.JenisKelamin, p.Agama, p.NIK, p.Alamat, p.RT, p.RW,
		p.DesaKelurahan, p.Kecamatan, p.KabupatenKota, p.Provinsi, p.NoWA,
		p.NoNPWP, p.AlamatEmail, p.PendidikanTerakhir, p.TahunLulusSMA, model.StatusDraft)
	if err != nil {
		return 0, fmt.Errorf("menyimpan pendaftaran: %w", err)
	}
	return res.LastInsertId()
}

func (r *PendaftaranRepository) Update(ctx context.Context, p *model.Pendaftaran) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE pendaftaran SET
			prodi_id = ?, nama_lengkap = ?, nama_ibu_kandung = ?, tempat_lahir = ?,
			tanggal_lahir = ?, jenis_kelamin = ?, agama = ?, nik_noktp = ?,
			alamat = ?, rt = ?, rw = ?, desa_kelurahan = ?, kecamatan = ?,
			kabupaten_kota = ?, provinsi = ?, no_wa = ?, no_npwp = ?,
			alamat_email = ?, pendidikan_terakhir = ?, tahun_lulus_sma = ?
		WHERE id = ?`,
		p.ProdiID, p.NamaLengkap, p.NamaIbuKandung, p.TempatLahir,
		p.TanggalLahir, p.JenisKelamin, p.Agama, p.NIK, p.Alamat, p.RT, p.RW,
		p.DesaKelurahan, p.Kecamatan, p.KabupatenKota, p.Provinsi, p.NoWA,
		p.NoNPWP, p.AlamatEmail, p.PendidikanTerakhir, p.TahunLulusSMA, p.ID)
	if err != nil {
		return fmt.Errorf("mengubah pendaftaran: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return model.WrapNotFound("pendaftaran")
	}
	return nil
}

func (r *PendaftaranRepository) GetByID(ctx context.Context, id int64) (*model.Pendaftaran, error) {
	var p model.Pendaftaran
	err := r.db.GetContext(ctx, &p, pendaftaranSelect+" WHERE p.id = ?", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.WrapNotFound("pendaftaran")
	}
	if err != nil {
		return nil, fmt.Errorf("mengambil pendaftaran: %w", err)
	}
	return &p, nil
}

func (r *PendaftaranRepository) GetByUserID(ctx context.Context, userID int64) (*model.Pendaftaran, error) {
	var p model.Pendaftaran
	err := r.db.GetContext(ctx, &p, pendaftaranSelect+" WHERE p.user_id = ?", userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.WrapNotFound("pendaftaran")
	}
	if err != nil {
		return nil, fmt.Errorf("mengambil pendaftaran: %w", err)
	}
	return &p, nil
}

func (r *PendaftaranRepository) List(ctx context.Context, f PendaftaranFilter) ([]model.Pendaftaran, int, error) {
	where := []string{"1=1"}
	args := []any{}

	if f.ProdiID != nil {
		where = append(where, "p.prodi_id = ?")
		args = append(args, *f.ProdiID)
	}
	if f.UserID != nil {
		where = append(where, "p.user_id = ?")
		args = append(args, *f.UserID)
	}
	if f.Status != "" {
		where = append(where, "p.status = ?")
		args = append(args, f.Status)
	}
	if f.Search != "" {
		where = append(where, "(p.nama_lengkap LIKE ? OR p.nik_noktp LIKE ?)")
		like := "%" + f.Search + "%"
		args = append(args, like, like)
	}
	clause := " WHERE " + strings.Join(where, " AND ")

	var total int
	if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM pendaftaran p"+clause, args...); err != nil {
		return nil, 0, fmt.Errorf("menghitung pendaftaran: %w", err)
	}

	limit := f.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	query := pendaftaranSelect + clause + " ORDER BY p.created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, f.Offset)

	var rows []model.Pendaftaran
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, 0, fmt.Errorf("mengambil daftar pendaftaran: %w", err)
	}
	return rows, total, nil
}

func (r *PendaftaranRepository) UpdateStatus(ctx context.Context, id int64, status, catatan string) error {
	res, err := r.db.ExecContext(ctx,
		"UPDATE pendaftaran SET status = ?, catatan_status = ? WHERE id = ?", status, catatan, id)
	if err != nil {
		return fmt.Errorf("mengubah status pendaftaran: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return model.WrapNotFound("pendaftaran")
	}
	return nil
}

// --- Berkas ---

func (r *PendaftaranRepository) UpsertBerkas(ctx context.Context, b *model.Berkas) (string, error) {
	var oldPath string
	err := r.db.GetContext(ctx, &oldPath,
		"SELECT path FROM berkas WHERE pendaftaran_id = ? AND jenis = ?", b.PendaftaranID, b.Jenis)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("membaca berkas lama: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO berkas (pendaftaran_id, jenis, nama_asli, path, mime_type, ukuran, status)
		VALUES (?, ?, ?, ?, ?, ?, 'menunggu')
		ON DUPLICATE KEY UPDATE
			nama_asli = VALUES(nama_asli),
			path = VALUES(path),
			mime_type = VALUES(mime_type),
			ukuran = VALUES(ukuran),
			status = 'menunggu',
			catatan = NULL,
			uploaded_at = CURRENT_TIMESTAMP,
			verified_by = NULL,
			verified_at = NULL`,
		b.PendaftaranID, b.Jenis, b.NamaAsli, b.Path, b.MimeType, b.Ukuran)
	if err != nil {
		return "", fmt.Errorf("menyimpan berkas: %w", err)
	}
	return oldPath, nil
}

func (r *PendaftaranRepository) GetBerkasByID(ctx context.Context, id int64) (*model.Berkas, error) {
	var b model.Berkas
	err := r.db.GetContext(ctx, &b, "SELECT * FROM berkas WHERE id = ?", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.WrapNotFound("berkas")
	}
	if err != nil {
		return nil, fmt.Errorf("mengambil berkas: %w", err)
	}
	return &b, nil
}

func (r *PendaftaranRepository) ListBerkas(ctx context.Context, pendaftaranID int64) ([]model.Berkas, error) {
	var rows []model.Berkas
	if err := r.db.SelectContext(ctx, &rows,
		"SELECT * FROM berkas WHERE pendaftaran_id = ? ORDER BY jenis", pendaftaranID); err != nil {
		return nil, fmt.Errorf("mengambil daftar berkas: %w", err)
	}
	return rows, nil
}

func (r *PendaftaranRepository) VerifyBerkas(ctx context.Context, berkasID, verifierID int64, status, catatan string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE berkas SET status = ?, catatan = ?, verified_by = ?, verified_at = CURRENT_TIMESTAMP
		WHERE id = ?`, status, catatan, verifierID, berkasID)
	if err != nil {
		return fmt.Errorf("verifikasi berkas: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return model.WrapNotFound("berkas")
	}
	return nil
}

func (r *PendaftaranRepository) CountBerkasByStatus(ctx context.Context, pendaftaranID int64) (map[string]int, error) {
	var rows []struct {
		Status string `db:"status"`
	}
	if err := r.db.SelectContext(ctx, &rows,
		"SELECT status FROM berkas WHERE pendaftaran_id = ?", pendaftaranID); err != nil {
		return nil, fmt.Errorf("menghitung berkas: %w", err)
	}
	result := make(map[string]int)
	for _, row := range rows {
		result[row.Status]++
	}
	return result, nil
}

// --- Asesmen ---

func (r *PendaftaranRepository) CreateAssesmen(ctx context.Context, a *model.Assesmen) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO assesmen (pendaftaran_id, nama_assesmen, nilai, catatan, dinilai_oleh)
		VALUES (?, ?, ?, ?, ?)`,
		a.PendaftaranID, a.NamaAssesmen, a.Nilai, a.Catatan, a.DinilaiOleh)
	if err != nil {
		return 0, fmt.Errorf("menyimpan asesmen: %w", err)
	}
	return res.LastInsertId()
}

func (r *PendaftaranRepository) ListAssesmen(ctx context.Context, pendaftaranID int64) ([]model.Assesmen, error) {
	var rows []model.Assesmen
	if err := r.db.SelectContext(ctx, &rows,
		"SELECT * FROM assesmen WHERE pendaftaran_id = ? ORDER BY created_at", pendaftaranID); err != nil {
		return nil, fmt.Errorf("mengambil asesmen: %w", err)
	}
	return rows, nil
}

// --- Pengalaman kerja ---

func (r *PendaftaranRepository) CreatePengalaman(ctx context.Context, p *model.PengalamanKerja) (int64, error) {
	var tahunSelesai any
	if p.TahunSelesai != 0 {
		tahunSelesai = p.TahunSelesai
	}
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO pengalaman_kerja (pendaftaran_id, nama_perusahaan, posisi, tahun_mulai, tahun_selesai, keterangan)
		VALUES (?, ?, ?, ?, ?, ?)`,
		p.PendaftaranID, p.NamaPerusahaan, p.Posisi, p.TahunMulai, tahunSelesai, p.Keterangan)
	if err != nil {
		return 0, fmt.Errorf("menyimpan pengalaman kerja: %w", err)
	}
	return res.LastInsertId()
}

func (r *PendaftaranRepository) ListPengalaman(ctx context.Context, pendaftaranID int64) ([]model.PengalamanKerja, error) {
	var rows []model.PengalamanKerja
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT id, pendaftaran_id, nama_perusahaan, posisi, tahun_mulai,
		       COALESCE(tahun_selesai, 0) AS tahun_selesai, COALESCE(keterangan, '') AS keterangan,
		       created_at, updated_at
		FROM pengalaman_kerja WHERE pendaftaran_id = ? ORDER BY tahun_mulai DESC`, pendaftaranID); err != nil {
		return nil, fmt.Errorf("mengambil pengalaman kerja: %w", err)
	}
	return rows, nil
}

func (r *PendaftaranRepository) DeletePengalaman(ctx context.Context, id, pendaftaranID int64) error {
	res, err := r.db.ExecContext(ctx,
		"DELETE FROM pengalaman_kerja WHERE id = ? AND pendaftaran_id = ?", id, pendaftaranID)
	if err != nil {
		return fmt.Errorf("menghapus pengalaman kerja: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return model.WrapNotFound("pengalaman kerja")
	}
	return nil
}
