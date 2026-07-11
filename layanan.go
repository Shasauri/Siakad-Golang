package main

import (
	"fmt"
	"sort"
)

// HitungIPK adalah pure function untuk menghitung rata-rata terbobot IPK mahasiswa.
func HitungIPK(daftar []Nilai) float64 {
	// Menghindari division by zero jika daftar kosong
	if len(daftar) == 0 {
		return 0.0
	}

	var totalBobot float64
	var totalSKS int

	for _, n := range daftar {
		totalBobot += float64(n.SKS) * n.Mutu
		totalSKS += n.SKS
	}

	// Menghindari division by zero jika total SKS = 0
	if totalSKS == 0 {
		return 0.0
	}

	return totalBobot / float64(totalSKS)
}

// InputNilai memvalidasi dan menyimpan baris nilai baru, lalu memicu kalkulasi ulang IPK.
func InputNilai(repo MahasiswaRepository, dbNilai map[string][]Nilai, n Nilai) error {
	// 1. Validasi SKS
	if n.SKS <= 0 {
		return fmt.Errorf("validasi input gagal: %w", ErrSKSTidakValid)
	}

	// 2. Validasi rentang nilai mutu
	if n.Mutu < 0.0 || n.Mutu > 4.0 {
		return fmt.Errorf("validasi input gagal: %w", ErrNilaiTidakValid)
	}

	// 3. Validasi integritas referensi (NIM harus terdaftar di sistem)
	mhs, err := repo.Cari(n.NIM)
	if err != nil {
		return fmt.Errorf("gagal menemukan referensi: %w", ErrMahasiswaTidakAda)
	}

	// 4. Menyimpan baris nilai baru ke map penyimpanan nilai
	dbNilai[n.NIM] = append(dbNilai[n.NIM], n)

	// 5. Kalkulasi ulang IPK berdasarkan data terbaru
	ipkBaru := HitungIPK(dbNilai[n.NIM])

	// 6. Memperbarui field IPK dan menyimpannya kembali ke repository
	mhs.IPK = ipkBaru
	return repo.Update(mhs)
}

// PerJurusan mengelompokkan mahasiswa berdasarkan field Jurusan menggunakan map bersarang.
func PerJurusan(repo MahasiswaRepository) map[string][]Mahasiswa {
	hasil := make(map[string][]Mahasiswa)
	semuaMhs := repo.Semua()

	for _, m := range semuaMhs {
		hasil[m.Jurusan] = append(hasil[m.Jurusan], m)
	}

	return hasil
}

// TopIPK mengembalikan maksimal n mahasiswa teratas berdasarkan IPK.
func TopIPK(repo MahasiswaRepository, n int) []Mahasiswa {
	semuaMhs := repo.Semua()

	// Mengurutkan mahasiswa secara menurun (descending) berdasarkan IPK
	sort.Slice(semuaMhs, func(i, j int) bool {
		return semuaMhs[i].IPK > semuaMhs[j].IPK
	})

	// Jika jumlah total mahasiswa kurang dari n, kembalikan semua data yang sudah terurut
	if len(semuaMhs) < n {
		return semuaMhs
	}

	return semuaMhs[:n]
}
