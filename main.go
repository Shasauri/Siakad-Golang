package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// helper fungsi untuk mengecek apakah string hanya berisi angka
func isAngka(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func main() {
	repo := NewMemoryRepo()
	dbNilai := make(map[string][]Nilai) // State terpisah untuk menyimpan riwayat nilai
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=================================================")
		fmt.Println("       SISTEM INFORMASI AKADEMIK MINI")
		fmt.Println("=================================================")
		fmt.Println("1. Tambah Mahasiswa Baru")
		fmt.Println("2. Tampilkan Semua Mahasiswa")
		fmt.Println("3. Cari Mahasiswa (via NIM)")
		fmt.Println("4. Input Nilai Mata Kuliah")
		fmt.Println("5. Laporan Pengelompokan Per Jurusan")
		fmt.Println("6. Peringkat Top IPK Mahasiswa")
		fmt.Println("7. Hapus Data Mahasiswa")
		fmt.Println("8. Keluar dari Program")
		fmt.Println("=================================================")
		fmt.Print("Pilihan Anda [1-8]: ")

		scanner.Scan()
		pilihan := strings.TrimSpace(scanner.Text())

		switch pilihan {
		case "1":
			fmt.Print("Masukkan NIM (8 digit angka): ")
			scanner.Scan()
			nim := strings.TrimSpace(scanner.Text())

			if len(nim) != 8 || !isAngka(nim) {
				fmt.Printf("[GAGAL] %v\n", ErrNIMTidakValid)
				continue
			}

			fmt.Print("Masukkan Nama: ")
			scanner.Scan()
			nama := strings.TrimSpace(scanner.Text())

			fmt.Print("Masukkan Jurusan: ")
			scanner.Scan()
			jurusan := strings.TrimSpace(scanner.Text())

			mhsBaru := Mahasiswa{
				NIM:     nim,
				Nama:    nama,
				Jurusan: jurusan,
				IPK:     0.0,
				Status:  "Aktif",
			}

			err := repo.Tambah(mhsBaru)
			if err != nil {
				if errors.Is(err, ErrMahasiswaSudahAda) {
					fmt.Println("[GAGAL] NIM sudah terdaftar di sistem!")
				} else {
					fmt.Println("[GAGAL]", err)
				}
			} else {
				fmt.Println("[SUKSES] Mahasiswa berhasil ditambahkan.")
			}

		case "2":
			mhs := repo.Semua()
			if len(mhs) == 0 {
				fmt.Println("Belum ada data mahasiswa.")
			} else {
				fmt.Println("\n--- DAFTAR MAHASISWA ---")
				for _, m := range mhs {
					fmt.Println(m.Ringkas())
				}
			}

		case "3":
			fmt.Print("Masukkan NIM yang dicari: ")
			scanner.Scan()
			nim := strings.TrimSpace(scanner.Text())

			m, err := repo.Cari(nim)
			if err != nil {
				if errors.Is(err, ErrMahasiswaTidakAda) {
					fmt.Println("[GAGAL] Mahasiswa dengan NIM tersebut tidak ditemukan.")
				}
			} else {
				fmt.Println("\n[DITEMUKAN]", m.Ringkas())
			}

		case "4":
			fmt.Print("Masukkan NIM: ")
			scanner.Scan()
			nim := strings.TrimSpace(scanner.Text())

			fmt.Print("Masukkan Kode MK: ")
			scanner.Scan()
			kode := strings.TrimSpace(scanner.Text())

			fmt.Print("Masukkan Nama MK: ")
			scanner.Scan()
			namaMK := strings.TrimSpace(scanner.Text())

			fmt.Print("Masukkan SKS (angka): ")
			scanner.Scan()
			sksStr := strings.TrimSpace(scanner.Text())
			sks, _ := strconv.Atoi(sksStr)

			fmt.Print("Masukkan Nilai Mutu (0.0 - 4.0): ")
			scanner.Scan()
			mutuStr := strings.TrimSpace(scanner.Text())
			mutu, _ := strconv.ParseFloat(mutuStr, 64)

			n := Nilai{NIM: nim, KodeMK: kode, NamaMK: namaMK, SKS: sks, Mutu: mutu}

			err := InputNilai(repo, dbNilai, n)
			if err != nil {
				// Menggunakan errors.Is untuk mendeteksi spesifik sentinel error yang dibungkus (wrapped)
				if errors.Is(err, ErrMahasiswaTidakAda) {
					fmt.Println("[GAGAL] NIM tidak terdaftar!")
				} else if errors.Is(err, ErrSKSTidakValid) {
					fmt.Println("[GAGAL] SKS harus lebih dari 0!")
				} else if errors.Is(err, ErrNilaiTidakValid) {
					fmt.Println("[GAGAL] Nilai mutu harus antara 0.0 hingga 4.0!")
				} else {
					fmt.Println("[GAGAL]", err)
				}
			} else {
				fmt.Println("[SUKSES] Nilai berhasil diinput dan IPK diperbarui.")
			}

		case "5":
			laporan := PerJurusan(repo)
			fmt.Println("\n--- LAPORAN PER JURUSAN ---")
			for jurusan, daftar := range laporan {
				fmt.Printf("\nJurusan: %s (%d mahasiswa)\n", jurusan, len(daftar))
				for _, m := range daftar {
					fmt.Println(" -", m.Ringkas())
				}
			}

		case "6":
			fmt.Print("Masukkan jumlah Top IPK yang ingin ditampilkan: ")
			scanner.Scan()
			nStr := strings.TrimSpace(scanner.Text())
			n, err := strconv.Atoi(nStr)
			if err != nil || n <= 0 {
				fmt.Println("[GAGAL] Masukkan angka valid lebih dari 0.")
				continue
			}

			top := TopIPK(repo, n)
			fmt.Println("\n--- TOP", n, "MAHASISWA ---")
			for i, m := range top {
				fmt.Printf("%d. %s\n", i+1, m.Ringkas())
			}

		case "7":
			fmt.Print("Masukkan NIM mahasiswa yang akan dihapus: ")
			scanner.Scan()
			nim := strings.TrimSpace(scanner.Text())

			err := repo.Hapus(nim)
			if err != nil {
				if errors.Is(err, ErrMahasiswaTidakAda) {
					fmt.Println("[GAGAL] Mahasiswa tidak ditemukan.")
				}
			} else {
				// Bersihkan juga data nilainya jika dihapus
				delete(dbNilai, nim)
				fmt.Println("[SUKSES] Data mahasiswa berhasil dihapus.")
			}

		case "8":
			fmt.Println("Keluar dari program. Terima kasih!")
			os.Exit(0)

		default:
			fmt.Println("[GAGAL] Pilihan tidak valid, silakan masukkan angka 1-8.")
		}
	}
}
