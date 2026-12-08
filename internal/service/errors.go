package service

import (
	"errors"
)

// Kesalahan domain yang dipetakan handler ke status HTTP.
var (
	ErrForbidden   = errors.New("akses ditolak")
	ErrInvalid     = errors.New("data tidak valid")
	ErrConflict    = errors.New("data sudah ada")
	ErrWrongStatus = errors.New("status tidak memungkinkan untuk aksi ini")
)
