package main

import (
	"fmt"
	"os"
	"strings"
)

var topik = [3]string{"Perulangan", "Array", "Fungsi"}

func bacaAngka(label string, min, max int) int {
	for {
		fmt.Print(label)
		var teks string
		if _, err := fmt.Scan(&teks); err != nil {
			fmt.Println("\nInput berakhir, program dihentikan.")
			os.Exit(1)
		}
		var n int
		var sisa string
		jumlah, _ := fmt.Sscanf(teks+" .", "%d %s", &n, &sisa)
		if jumlah == 2 && sisa == "." && n >= min && n <= max {
			return n
		}
		fmt.Printf("Nilai harus bilangan bulat antara %d dan %d. Masukkan kembali.\n", min, max)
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
	if indeks == len(nilai) {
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
	var daftar []string
	for j := 0; j < 3; j++ {
		if nilai[j] < 55 {
			daftar = append(daftar, topik[j])
		}
	}
	if len(daftar) == 0 {
		return "Tidak ada"
	}
	return strings.Join(daftar, ", ")
}

func main() {
	var nim [10]string
	var nilai [10][3]int
	n := inputData(&nim, &nilai)

	for i := 0; i < n; i++ {
		rata, status := hitungStatus(nilai[i])
		fmt.Printf("%s %.2f %s - %s\n", nim[i], rata, status, topikLatihan(nilai[i]))
	}
}
