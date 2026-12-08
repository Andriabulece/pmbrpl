// Package storage menyimpan file berkas di disk lokal. Metadata tetap di MySQL.
package storage

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// AllowedExtensions adalah tipe file yang diterima.
var AllowedExtensions = map[string]bool{
	".pdf":  true,
	".jpg":  true,
	".jpeg": true,
	".png":  true,
}

// Local menyimpan berkas di bawah satu direktori dasar.
type Local struct {
	baseDir  string
	maxBytes int64
}

// NewLocal menyiapkan direktori penyimpanan.
func NewLocal(baseDir string, maxMB int64) (*Local, error) {
	abs, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("path upload tidak valid: %w", err)
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("membuat folder upload: %w", err)
	}
	if maxMB <= 0 {
		maxMB = 5
	}
	return &Local{baseDir: abs, maxBytes: maxMB * 1024 * 1024}, nil
}

// MaxBytes adalah batas ukuran file.
func (l *Local) MaxBytes() int64 { return l.maxBytes }

// Save menulis file dan mengembalikan path relatif terhadap baseDir.
func (l *Local) Save(r io.Reader, pendaftaranID int64, jenis, originalName string, size int64) (string, error) {
	if size > l.maxBytes {
		return "", fmt.Errorf("ukuran file melebihi batas %d MB", l.maxBytes/(1024*1024))
	}

	ext := strings.ToLower(filepath.Ext(originalName))
	if !AllowedExtensions[ext] {
		return "", errors.New("tipe file harus pdf, jpg, jpeg, atau png")
	}

	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("membuat nama file: %w", err)
	}
	name := fmt.Sprintf("%s-%s%s", jenis, hex.EncodeToString(random), ext)
	rel := filepath.ToSlash(filepath.Join(fmt.Sprintf("pendaftaran-%d", pendaftaranID), name))

	abs, err := l.resolve(rel)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o750); err != nil {
		return "", fmt.Errorf("membuat folder berkas: %w", err)
	}

	dst, err := os.OpenFile(abs, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return "", fmt.Errorf("membuka file tujuan: %w", err)
	}
	defer dst.Close()

	written, err := io.Copy(dst, io.LimitReader(r, l.maxBytes+1))
	if err != nil {
		os.Remove(abs)
		return "", fmt.Errorf("menulis file: %w", err)
	}
	if written > l.maxBytes {
		os.Remove(abs)
		return "", fmt.Errorf("ukuran file melebihi batas %d MB", l.maxBytes/(1024*1024))
	}
	return rel, nil
}

// Open membuka file tersimpan dengan proteksi path traversal.
func (l *Local) Open(rel string) (*os.File, error) {
	abs, err := l.resolve(rel)
	if err != nil {
		return nil, err
	}
	return os.Open(abs)
}

// Remove menghapus file lama, mengabaikan jika sudah tidak ada.
func (l *Local) Remove(rel string) {
	if rel == "" {
		return
	}
	if abs, err := l.resolve(rel); err == nil {
		_ = os.Remove(abs)
	}
}

func (l *Local) resolve(rel string) (string, error) {
	if rel == "" {
		return "", errors.New("path berkas kosong")
	}
	abs := filepath.Join(l.baseDir, filepath.FromSlash(rel))
	if !strings.HasPrefix(abs, l.baseDir+string(os.PathSeparator)) {
		return "", errors.New("path berkas tidak valid")
	}
	return abs, nil
}
