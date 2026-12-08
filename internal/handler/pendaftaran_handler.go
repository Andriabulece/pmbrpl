package handler

import (
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rpl/rpl-web/internal/model"
	"github.com/rpl/rpl-web/internal/rbac"
	"github.com/rpl/rpl-web/internal/repository"
	"github.com/rpl/rpl-web/internal/service"
)

// PendaftaranHandler menangani formulir, asesmen, dan pengalaman kerja.
type PendaftaranHandler struct {
	svc   *service.PendaftaranService
	users *repository.UserRepository
}

// NewPendaftaranHandler membuat handler pendaftaran.
func NewPendaftaranHandler(svc *service.PendaftaranService, users *repository.UserRepository) *PendaftaranHandler {
	return &PendaftaranHandler{svc: svc, users: users}
}

// SaveOwn membuat atau memperbarui pendaftaran milik user login.
func (h *PendaftaranHandler) SaveOwn(c *gin.Context) {
	var req model.PendaftaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "payload tidak valid")
		return
	}
	data, err := h.svc.CreateOrUpdateOwn(c.Request.Context(), Principal(c), req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// GetOwn mengambil pendaftaran milik user login.
func (h *PendaftaranHandler) GetOwn(c *gin.Context) {
	data, err := h.svc.GetOwn(c.Request.Context(), Principal(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// Submit mengajukan pendaftaran milik user login.
func (h *PendaftaranHandler) Submit(c *gin.Context) {
	data, err := h.svc.Submit(c.Request.Context(), Principal(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// List menampilkan pendaftaran sesuai cakupan peran.
func (h *PendaftaranHandler) List(c *gin.Context) {
	filter := repository.PendaftaranFilter{
		Status: strings.TrimSpace(c.Query("status")),
		Search: strings.TrimSpace(c.Query("search")),
		Limit:  queryInt(c, "limit", 20),
		Offset: (queryInt(c, "page", 1) - 1) * queryInt(c, "limit", 20),
	}
	if code := strings.TrimSpace(c.Query("prodi")); code != "" {
		prodi, err := h.users.FindProgramStudiByCode(c.Request.Context(), strings.ToUpper(code))
		if err != nil {
			respondError(c, err)
			return
		}
		filter.ProdiID = &prodi.ID
	}

	rows, total, err := h.svc.List(c.Request.Context(), Principal(c), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "meta": gin.H{"total": total}})
}

// Detail menampilkan satu pendaftaran.
func (h *PendaftaranHandler) Detail(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	data, err := h.svc.GetDetail(c.Request.Context(), Principal(c), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// Review mengubah status pendaftaran.
func (h *PendaftaranHandler) Review(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req struct {
		Status  string `json:"status"`
		Catatan string `json:"catatan"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "payload tidak valid")
		return
	}
	data, err := h.svc.ReviewStatus(c.Request.Context(), Principal(c), id, req.Status, req.Catatan)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// AddAssesmen menyimpan asesmen baru.
func (h *PendaftaranHandler) AddAssesmen(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req model.AssesmenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "payload tidak valid")
		return
	}
	data, err := h.svc.AddAssesmen(c.Request.Context(), Principal(c), id, req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

// ListAssesmen menampilkan asesmen sebuah pendaftaran.
func (h *PendaftaranHandler) ListAssesmen(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	rows, err := h.svc.ListAssesmen(c.Request.Context(), Principal(c), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}

// AddPengalaman menyimpan pengalaman kerja milik user login.
func (h *PendaftaranHandler) AddPengalaman(c *gin.Context) {
	var req model.PengalamanKerja
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "payload tidak valid")
		return
	}
	data, err := h.svc.AddPengalaman(c.Request.Context(), Principal(c), req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

// ListPengalaman menampilkan pengalaman kerja sebuah pendaftaran.
func (h *PendaftaranHandler) ListPengalaman(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	rows, err := h.svc.ListPengalaman(c.Request.Context(), Principal(c), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}

// DeletePengalaman menghapus pengalaman kerja milik user login.
func (h *PendaftaranHandler) DeletePengalaman(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.DeletePengalaman(c.Request.Context(), Principal(c), id); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "pengalaman kerja dihapus"})
}

// BerkasUpload menerima multipart file berkas pendaftaran.
func (h *PendaftaranHandler) BerkasUpload(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	p := Principal(c)
	if !p.Can(rbac.PermBerkasUpload) {
		abort(c, http.StatusForbidden, "akses ditolak")
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.svc.MaxUploadBytes()+(1<<20))
	header, err := c.FormFile("berkas")
	if err != nil {
		abort(c, http.StatusBadRequest, "file 'berkas' wajib diunggah")
		return
	}
	jenis := c.PostForm("jenis")
	file, err := header.Open()
	if err != nil {
		abort(c, http.StatusBadRequest, "file tidak dapat dibaca")
		return
	}
	defer file.Close()

	data, err := h.svc.UploadBerkas(c.Request.Context(), p, id, jenis, header.Filename,
		header.Header.Get("Content-Type"), header.Size, file)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

// BerkasList menampilkan metadata berkas pendaftaran.
func (h *PendaftaranHandler) BerkasList(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	rows, err := h.svc.ListBerkas(c.Request.Context(), Principal(c), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}

// BerkasDownload mengirim file dengan otorisasi.
func (h *PendaftaranHandler) BerkasDownload(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	berkas, reader, err := h.svc.DownloadBerkas(c.Request.Context(), Principal(c), id)
	if err != nil {
		respondError(c, err)
		return
	}
	defer reader.Close()

	contentType := mime.TypeByExtension(filepath.Ext(berkas.NamaAsli))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.Header("Content-Disposition", "attachment; filename=\""+sanitizeFilename(berkas.NamaAsli)+"\"")
	c.DataFromReader(http.StatusOK, berkas.Ukuran, contentType, reader, nil)
}

// BerkasVerify memverifikasi atau menolak berkas.
func (h *PendaftaranHandler) BerkasVerify(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req struct {
		Status  string `json:"status"`
		Catatan string `json:"catatan"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "payload tidak valid")
		return
	}
	if err := h.svc.VerifyBerkas(c.Request.Context(), Principal(c), id, req.Status, req.Catatan); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "status berkas diperbarui"})
}

func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		abort(c, http.StatusBadRequest, "id tidak valid")
		return 0, false
	}
	return id, true
}

func queryInt(c *gin.Context, key string, fallback int) int {
	value, err := strconv.Atoi(c.Query(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func sanitizeFilename(name string) string {
	return strings.NewReplacer(`"`, "", "\r", "", "\n", "").Replace(name)
}
