package main

import "errors"

var (
	ErrNIMTidakValid     = errors.New("NIM tidak valid: wajib 8 digit angka")
	ErrMahasiswaSudahAda = errors.New("mahasiswa sudah terdaftar")
	ErrMahasiswaTidakAda = errors.New("mahasiswa tidak ditemukan")
	ErrNilaiTidakValid   = errors.New("nilai mutu di luar rentang 0.0 - 4.0")
	ErrSKSTidakValid     = errors.New("bobot SKS tidak valid: harus > 0")
)
