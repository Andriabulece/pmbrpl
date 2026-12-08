package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/go-sql-driver/mysql"

	"github.com/rpl/rpl-web/internal/model"
	"github.com/rpl/rpl-web/internal/rbac"
	"github.com/rpl/rpl-web/internal/repository"
	"github.com/rpl/rpl-web/internal/storage"
)

// PendaftaranService berisi alur bisnis pendaftaran dan otorisasi datanya.
type PendaftaranService struct {
	repo  *repository.PendaftaranRepository
	users *repository.UserRepository
	files *storage.Local
}

// NewPendaftaranService membuat service pendaftaran.
func NewPendaftaranService(
	repo *repository.PendaftaranRepository,
	users *repository.UserRepository,
	files *storage.Local,
) *PendaftaranService {
	return &PendaftaranService{repo: repo, users: users, files: files}
}

// ProgramStudi mengembalikan daftar prodi.
func (s *PendaftaranService) ProgramStudi(ctx context.Context) ([]model.ProgramStudi, error) {
	return s.users.ListProgramStudi(ctx)
}

// MaxUploadBytes adalah batas ukuran file yang diterima.
func (s *PendaftaranService) MaxUploadBytes() int64 {
	return s.files.MaxBytes()
}

// CreateOrUpdateOwn menyimpan formulir milik mahasiswa yang login.
func (s *PendaftaranService) CreateOrUpdateOwn(ctx context.Context, p *rbac.Principal, req model.PendaftaranRequest) (*model.Pendaftaran, error) {
	existing, err := s.repo.GetByUserID(ctx, p.UserID)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return nil, err
	}

	if existing == nil {
		if !p.Can(rbac.PermPendaftaranCreate) {
			return nil, ErrForbidden
		}
	} else {
		if !p.Can(rbac.PermPendaftaranUpdate) {
			return nil, ErrForbidden
		}
		if existing.Status != model.StatusDraft && existing.Status != model.StatusDitolak {
			return nil, fmt.Errorf("%w: pendaftaran berstatus %s", ErrWrongStatus, existing.Status)
		}
	}

	prodi, err := s.users.FindProgramStudiByCode(ctx, strings.ToUpper(strings.TrimSpace(req.ProdiCode)))
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, fmt.Errorf("%w: program studi tidak dikenal", ErrInvalid)
		}
		return nil, err
	}

	data, err := req.Parse(prodi.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if err := data.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	data.UserID = p.UserID

	if existing == nil {
		id, err := s.repo.Create(ctx, data)
		if err != nil {
			return nil, normalizeWriteError(err)
		}
		return s.repo.GetByID(ctx, id)
	}

	data.ID = existing.ID
	if err := s.repo.Update(ctx, data); err != nil {
		return nil, normalizeWriteError(err)
	}
	return s.repo.GetByID(ctx, data.ID)
}

// GetOwn mengambil pendaftaran milik user yang login.
func (s *PendaftaranService) GetOwn(ctx context.Context, p *rbac.Principal) (*model.Pendaftaran, error) {
	data, err := s.repo.GetByUserID(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	if !p.Allows(rbac.PermPendaftaranRead, data.UserID, data.ProdiID) {
		return nil, ErrForbidden
	}
	return data, nil
}

// GetDetail mengambil satu pendaftaran dengan cek cakupan.
func (s *PendaftaranService) GetDetail(ctx context.Context, p *rbac.Principal, id int64) (*model.Pendaftaran, error) {
	data, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !p.Allows(rbac.PermPendaftaranRead, data.UserID, data.ProdiID) &&
		!p.Allows(rbac.PermPendaftaranReadAll, data.UserID, data.ProdiID) {
		return nil, ErrForbidden
	}
	return data, nil
}

// List mengembalikan daftar sesuai cakupan permission.
func (s *PendaftaranService) List(ctx context.Context, p *rbac.Principal, f repository.PendaftaranFilter) ([]model.Pendaftaran, int, error) {
	scope := p.Scope(rbac.PermPendaftaranRead)
	if p.Can(rbac.PermPendaftaranReadAll) {
		scope = rbac.ScopeAll
	}
	switch scope {
	case rbac.ScopeAll:
		// tanpa filter tambahan
	case rbac.ScopeProdi:
		prodiID := p.ProdiID
		f.ProdiID = &prodiID
	case rbac.ScopeOwn:
		userID := p.UserID
		f.UserID = &userID
	case rbac.ScopeNone:
		if p.Can(rbac.PermPendaftaranReadAll) {
			break
		}
		return nil, 0, ErrForbidden
	}
	return s.repo.List(ctx, f)
}

// Submit mengajukan pendaftaran setelah data dan berkas wajib lengkap.
func (s *PendaftaranService) Submit(ctx context.Context, p *rbac.Principal) (*model.Pendaftaran, error) {
	data, err := s.repo.GetByUserID(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	if !p.Allows(rbac.PermPendaftaranUpdate, data.UserID, data.ProdiID) {
		return nil, ErrForbidden
	}
	if data.Status != model.StatusDraft && data.Status != model.StatusDitolak {
		return nil, fmt.Errorf("%w: status saat ini %s", ErrWrongStatus, data.Status)
	}
	if err := data.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}

	uploaded, err := s.repo.ListBerkas(ctx, data.ID)
	if err != nil {
		return nil, err
	}
	have := make(map[string]bool, len(uploaded))
	for _, b := range uploaded {
		have[b.Jenis] = true
	}
	for _, wajib := range model.BerkasWajib() {
		if !have[wajib] {
			return nil, fmt.Errorf("%w: berkas %s belum diunggah", ErrInvalid, model.JenisBerkasLabels[wajib])
		}
	}

	if err := s.repo.UpdateStatus(ctx, data.ID, model.StatusDiajukan, ""); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, data.ID)
}

// ReviewStatus mengubah status pendaftaran oleh verifikator.
func (s *PendaftaranService) ReviewStatus(ctx context.Context, p *rbac.Principal, id int64, status, catatan string) (*model.Pendaftaran, error) {
	switch status {
	case model.StatusDiverifikasi, model.StatusDiterima, model.StatusDitolak:
	default:
		return nil, fmt.Errorf("%w: status review tidak dikenal", ErrInvalid)
	}

	data, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !p.Allows(rbac.PermPendaftaranReview, data.UserID, data.ProdiID) {
		return nil, ErrForbidden
	}
	if data.Status == model.StatusDraft {
		return nil, fmt.Errorf("%w: pendaftaran belum diajukan", ErrWrongStatus)
	}
	if err := s.repo.UpdateStatus(ctx, id, status, strings.TrimSpace(catatan)); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

// AddAssesmen menyimpan penilaian untuk satu pendaftaran.
func (s *PendaftaranService) AddAssesmen(ctx context.Context, p *rbac.Principal, pendaftaranID int64, req model.AssesmenRequest) (*model.Assesmen, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	data, err := s.repo.GetByID(ctx, pendaftaranID)
	if err != nil {
		return nil, err
	}
	if !p.Allows(rbac.PermAssesmenCreate, data.UserID, data.ProdiID) {
		return nil, ErrForbidden
	}

	a := &model.Assesmen{
		PendaftaranID: pendaftaranID,
		NamaAssesmen:  strings.TrimSpace(req.NamaAssesmen),
		Nilai:         req.Nilai,
		Catatan:       strings.TrimSpace(req.Catatan),
		DinilaiOleh:   p.UserID,
	}
	id, err := s.repo.CreateAssesmen(ctx, a)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.ListAssesmen(ctx, pendaftaranID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	return a, nil
}

// ListAssesmen mengambil asesmen pendaftaran yang boleh dibaca.
func (s *PendaftaranService) ListAssesmen(ctx context.Context, p *rbac.Principal, pendaftaranID int64) ([]model.Assesmen, error) {
	data, err := s.repo.GetByID(ctx, pendaftaranID)
	if err != nil {
		return nil, err
	}
	if !p.Allows(rbac.PermAssesmenRead, data.UserID, data.ProdiID) {
		return nil, ErrForbidden
	}
	return s.repo.ListAssesmen(ctx, pendaftaranID)
}

// AddPengalaman menyimpan riwayat kerja milik mahasiswa.
func (s *PendaftaranService) AddPengalaman(ctx context.Context, p *rbac.Principal, req model.PengalamanKerja) (*model.PengalamanKerja, error) {
	data, err := s.repo.GetByUserID(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	if !p.Allows(rbac.PermPengalamanManage, data.UserID, data.ProdiID) {
		return nil, ErrForbidden
	}
	req.ID = 0
	req.PendaftaranID = data.ID
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	id, err := s.repo.CreatePengalaman(ctx, &req)
	if err != nil {
		return nil, err
	}
	req.ID = id
	return &req, nil
}

// ListPengalaman mengambil pengalaman kerja sebuah pendaftaran.
func (s *PendaftaranService) ListPengalaman(ctx context.Context, p *rbac.Principal, pendaftaranID int64) ([]model.PengalamanKerja, error) {
	data, err := s.repo.GetByID(ctx, pendaftaranID)
	if err != nil {
		return nil, err
	}
	if !p.Allows(rbac.PermPengalamanRead, data.UserID, data.ProdiID) &&
		!p.Allows(rbac.PermPengalamanManage, data.UserID, data.ProdiID) {
		return nil, ErrForbidden
	}
	return s.repo.ListPengalaman(ctx, pendaftaranID)
}

// DeletePengalaman menghapus pengalaman kerja milik sendiri.
func (s *PendaftaranService) DeletePengalaman(ctx context.Context, p *rbac.Principal, id int64) error {
	data, err := s.repo.GetByUserID(ctx, p.UserID)
	if err != nil {
		return err
	}
	if !p.Allows(rbac.PermPengalamanManage, data.UserID, data.ProdiID) {
		return ErrForbidden
	}
	return s.repo.DeletePengalaman(ctx, id, data.ID)
}

// UploadBerkas menyimpan file fisik dan metadata berkas milik mahasiswa.
func (s *PendaftaranService) UploadBerkas(ctx context.Context, p *rbac.Principal, pendaftaranID int64, jenis, namaAsli, mimeType string, size int64, src io.Reader) (*model.Berkas, error) {
	data, err := s.repo.GetByID(ctx, pendaftaranID)
	if err != nil {
		return nil, err
	}
	if !p.Allows(rbac.PermBerkasUpload, data.UserID, data.ProdiID) {
		return nil, ErrForbidden
	}
	if err := model.ValidateBerkas(jenis, namaAsli, size, s.files.MaxBytes()); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}

	path, err := s.files.Save(src, pendaftaranID, jenis, namaAsli, size)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}

	b := &model.Berkas{
		PendaftaranID: pendaftaranID,
		Jenis:         jenis,
		NamaAsli:      namaAsli,
		Path:          path,
		MimeType:      mimeType,
		Ukuran:        size,
	}
	oldPath, err := s.repo.UpsertBerkas(ctx, b)
	if err != nil {
		s.files.Remove(path)
		return nil, err
	}
	s.files.Remove(oldPath)
	return b, nil
}

// ListBerkas mengambil metadata berkas sebuah pendaftaran.
func (s *PendaftaranService) ListBerkas(ctx context.Context, p *rbac.Principal, pendaftaranID int64) ([]model.Berkas, error) {
	data, err := s.repo.GetByID(ctx, pendaftaranID)
	if err != nil {
		return nil, err
	}
	if !p.Allows(rbac.PermBerkasRead, data.UserID, data.ProdiID) &&
		!p.Allows(rbac.PermBerkasReadAll, data.UserID, data.ProdiID) {
		return nil, ErrForbidden
	}
	return s.repo.ListBerkas(ctx, pendaftaranID)
}

// DownloadBerkas membuka file setelah otorisasi lolos.
func (s *PendaftaranService) DownloadBerkas(ctx context.Context, p *rbac.Principal, berkasID int64) (*model.Berkas, io.ReadCloser, error) {
	b, err := s.repo.GetBerkasByID(ctx, berkasID)
	if err != nil {
		return nil, nil, err
	}
	data, err := s.repo.GetByID(ctx, b.PendaftaranID)
	if err != nil {
		return nil, nil, err
	}
	if !p.Allows(rbac.PermBerkasRead, data.UserID, data.ProdiID) &&
		!p.Allows(rbac.PermBerkasReadAll, data.UserID, data.ProdiID) {
		return nil, nil, ErrForbidden
	}
	file, err := s.files.Open(b.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("membuka file: %w", err)
	}
	return b, file, nil
}

// VerifyBerkas memvalidasi/menolak berkas. Verifikasi bukti bayar hanya boleh
// dilakukan role yang punya berkas:verify_payment.
func (s *PendaftaranService) VerifyBerkas(ctx context.Context, p *rbac.Principal, berkasID int64, status, catatan string) error {
	if status != model.BerkasValid && status != model.BerkasDitolak {
		return fmt.Errorf("%w: status berkas tidak dikenal", ErrInvalid)
	}
	b, err := s.repo.GetBerkasByID(ctx, berkasID)
	if err != nil {
		return err
	}
	data, err := s.repo.GetByID(ctx, b.PendaftaranID)
	if err != nil {
		return err
	}

	allowed := p.Allows(rbac.PermBerkasVerify, data.UserID, data.ProdiID)
	if !allowed && b.Jenis == model.BerkasBuktiBayar {
		allowed = p.Allows(rbac.PermBerkasVerifyPayment, data.UserID, data.ProdiID)
	}
	if !allowed {
		return ErrForbidden
	}
	return s.repo.VerifyBerkas(ctx, berkasID, p.UserID, status, strings.TrimSpace(catatan))
}

func normalizeWriteError(err error) error {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return fmt.Errorf("%w: NIK atau data pendaftaran sudah dipakai", ErrConflict)
	}
	return err
}
