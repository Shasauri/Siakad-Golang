package main

import "fmt"

// Mahasiswa merepresentasikan data profil mahasiswa akademis.
type Mahasiswa struct {
	NIM     string  // Unik, wajib tepat 8 digit angka [cite: 21]
	Nama    string  // Nama lengkap mahasiswa
	Jurusan string  // Nama program studi atau jurusan [cite: 22]
	IPK     float64 // Indeks Prestasi Kumulatif, dihitung otomatis [cite: 23]
	Status  string  // Status akademik: "Aktif", "Cuti", atau "Lulus" [cite: 24]
}

// Ringkas mengembalikan representasi teks satu baris dari data Mahasiswa.
// Method ini menggunakan Value Receiver karena hanya membaca data[cite: 25, 26].
func (m Mahasiswa) Ringkas() string {
	return fmt.Sprintf("[%s] %s - %s | IPK: %.2f (%s)", m.NIM, m.Nama, m.Jurusan, m.IPK, m.Status)
}

// Nilai merepresentasikan satu baris catatan nilai mata kuliah.
type Nilai struct {
	NIM    string  // Foreign key merujuk ke Mahasiswa.NIM [cite: 30]
	KodeMK string  // Kode unik mata kuliah [cite: 31]
	NamaMK string  // Nama mata kuliah [cite: 32]
	SKS    int     // Bobot SKS, wajib > 0 [cite: 33]
	Mutu   float64 // Nilai mutu dalam skala 0.0 hingga 4.0 [cite: 34]
}
