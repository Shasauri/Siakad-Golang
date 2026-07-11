package main

// MahasiswaRepository adalah kontrak interface wajib untuk abstraksi penyimpanan data.
// Definisi ini persis seperti yang disyaratkan oleh dokumen PRD.
type MahasiswaRepository interface {
	Tambah(m Mahasiswa) error
	Cari(nim string) (Mahasiswa, error)
	Semua() []Mahasiswa
	Update(m Mahasiswa) error
	Hapus(nim string) error
}

// memoryRepo adalah implementasi in-memory dari MahasiswaRepository.
type memoryRepo struct {
	dataMahasiswa map[string]Mahasiswa
	dataNilai     map[string][]Nilai // Disiapkan untuk menyimpan data nilai mahasiswa
}

// NewMemoryRepo adalah constructor untuk menginisialisasi repository.
func NewMemoryRepo() *memoryRepo {
	return &memoryRepo{
		dataMahasiswa: make(map[string]Mahasiswa),
		dataNilai:     make(map[string][]Nilai),
	}
}

// Tambah memasukkan data mahasiswa baru, mengembalikan error jika NIM sudah ada.
func (r *memoryRepo) Tambah(m Mahasiswa) error {
	if _, exists := r.dataMahasiswa[m.NIM]; exists {
		return ErrMahasiswaSudahAda
	}
	r.dataMahasiswa[m.NIM] = m
	return nil
}

// Cari mengembalikan data mahasiswa berdasarkan NIM, error jika tidak ditemukan.
func (r *memoryRepo) Cari(nim string) (Mahasiswa, error) {
	m, exists := r.dataMahasiswa[nim]
	if !exists {
		return Mahasiswa{}, ErrMahasiswaTidakAda
	}
	return m, nil
}

// Semua mengembalikan seluruh data mahasiswa dalam bentuk slice.
func (r *memoryRepo) Semua() []Mahasiswa {
	var result []Mahasiswa
	for _, m := range r.dataMahasiswa {
		result = append(result, m)
	}
	return result
}

// Update memperbarui data mahasiswa yang sudah ada, error jika NIM tidak ditemukan.
func (r *memoryRepo) Update(m Mahasiswa) error {
	if _, exists := r.dataMahasiswa[m.NIM]; !exists {
		return ErrMahasiswaTidakAda
	}
	r.dataMahasiswa[m.NIM] = m
	return nil
}

// Hapus menghapus data mahasiswa berdasarkan NIM, error jika tidak ditemukan.
func (r *memoryRepo) Hapus(nim string) error {
	if _, exists := r.dataMahasiswa[nim]; !exists {
		return ErrMahasiswaTidakAda
	}
	delete(r.dataMahasiswa, nim)
	return nil
}
