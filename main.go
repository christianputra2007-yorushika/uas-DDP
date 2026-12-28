package main

import (
	"fmt"
	"os"
)

var topik = [3]string{"Perulangan", "Array", "Fungsi"}

func bacaAngka(label string, min, max int) int {
	for {
		var n int
		fmt.Print(label)
		_, err := fmt.Scan(&n)
		if err == nil && n >= min && n <= max {
			return n
		}
		fmt.Printf("Nilai harus antara %d dan %d. Masukkan kembali.\n", min, max)
	}
}

func inputData(nim *[10]string, nilai *[10][3]int) int {
	n := bacaAngka("Jumlah mahasiswa (1-10): ", 1, 10)
	for i := 0; i < n; i++ {
		fmt.Printf("\nMahasiswa %d dari %d\nNIM : ", i+1, n)
		fmt.Scan(&nim[i])
		for j := 0; j < 3; j++ {
			nilai[i][j] = bacaAngka("Nilai "+topik[j]+" : ", 0, 100)
		}
	}
	return n
}

func jumlahNilai(nilai [3]int, indeks int) int {
	if indeks == 3 {
		return 0
	}
	return nilai[indeks] + jumlahNilai(nilai, indeks+1)
}

func hitungStatus(nilai [3]int) (float64, string) {
	rata := float64(jumlahNilai(nilai, 0)) / 3.0
	if rata >= 55 {
		return rata, "Lulus"
	}
	return rata, "Tidak Lulus"
}

func topikLatihan(nilai [3]int) string {
	hasil := ""
	for j := 0; j < 3; j++ {
		if nilai[j] < 55 {
			if hasil != "" {
				hasil += ", "
			}
			hasil += topik[j]
		}
	}
	if hasil == "" {
		return "Tidak ada"
	}
	return hasil
}

func buatRekap(nim [10]string, nilai [10][3]int, n int) string {
	lulus, tidakLulus := 0, 0
	teks := "REKAP PER MAHASISWA\n"
	teks += fmt.Sprintf("%-12s %-10s %-5s %-6s %-9s %-11s %s\n", "NIM", "Perulangan", "Array", "Fungsi", "Rata-rata", "Status", "Perlu latihan")
	for i := 0; i < n; i++ {
		rata, status := hitungStatus(nilai[i])
		if status == "Lulus" {
			lulus++
		} else {
			tidakLulus++
		}
		teks += fmt.Sprintf("%-12s %-10d %-5d %-6d %-9.2f %-11s %s\n", nim[i], nilai[i][0], nilai[i][1], nilai[i][2], rata, status, topikLatihan(nilai[i]))
	}

	teks += fmt.Sprintf("\nREKAP KELAS\nJumlah mahasiswa : %d\nLulus            : %d\nTidak Lulus      : %d\n", n, lulus, tidakLulus)

	teks += "\nREKAP PER TOPIK\n"
	teks += fmt.Sprintf("%-12s %-10s %-19s %s\n", "Topik", "Rata-rata", "Jumlah di bawah 55", "NIM di bawah 55")
	for j := 0; j < 3; j++ {
		total := 0
		jumlah := 0
		daftar := ""
		for i := 0; i < n; i++ {
			total += nilai[i][j]
			if nilai[i][j] < 55 {
				if daftar != "" {
					daftar += ", "
				}
				daftar += nim[i]
				jumlah++
			}
		}
		if daftar == "" {
			daftar = "-"
		}
		teks += fmt.Sprintf("%-12s %-10.2f %-19d %s\n", topik[j], float64(total)/float64(n), jumlah, daftar)
	}
	return teks
}

func simpanRekap(teks string) {
	if err := os.WriteFile("rekap.txt", []byte(teks), 0644); err != nil {
		fmt.Println("Gagal menyimpan rekap.txt:", err)
		return
	}
	fmt.Println("Rekap berhasil disimpan ke rekap.txt.")
}

func main() {
	var nim [10]string
	var nilai [10][3]int
	n := inputData(&nim, &nilai)
	teks := buatRekap(nim, nilai, n)
	fmt.Print("\n" + teks)
	simpanRekap(teks)
}
