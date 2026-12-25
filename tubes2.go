package main

import "fmt"

func main() {
	var jenisHasilPanen, kualitasProduk, lanjut string
	var beratKg, hargaJualPerKg, biayaProduksi, pendapatan, keuntungan int64
	var jumlahData int
	var totalPendapatan, totalBiaya, totalKeuntungan int64

	jumlahData = 0
	totalPendapatan = 0
	totalBiaya = 0
	totalKeuntungan = 0
	lanjut = "ya"

	fmt.Println("==========================================")
	fmt.Println("   PROGRAM KEUNTUNGAN HASIL PERTANIAN")
	fmt.Println("==========================================")

	for lanjut == "ya" {
		jumlahData = jumlahData + 1
		fmt.Println("")
		fmt.Println("--- Input Data ke-", jumlahData, "---")

		fmt.Println("Jenis hasil panen dan kualitas produk (pisahkan spasi):")
		fmt.Print("Input: ")
		fmt.Scanln(&jenisHasilPanen, &kualitasProduk)

		fmt.Println("Berat hasil panen (kg, harus > 0):")
		fmt.Print("Input: ")
		fmt.Scanln(&beratKg)
		for beratKg <= 0 {
			fmt.Println("Error: Berat harus lebih dari 0.")
			fmt.Print("Input ulang: ")
			fmt.Scanln(&beratKg)
		}

		fmt.Println("Harga jual per kg (Rp, harus > 0):")
		fmt.Print("Input: ")
		fmt.Scanln(&hargaJualPerKg)
		for hargaJualPerKg <= 0 {
			fmt.Println("Error: Harga jual harus lebih dari 0.")
			fmt.Print("Input ulang: ")
			fmt.Scanln(&hargaJualPerKg)
		}

		fmt.Println("Total biaya produksi (Rp, minimal 0):")
		fmt.Print("Input: ")
		fmt.Scanln(&biayaProduksi)
		for biayaProduksi < 0 {
			fmt.Println("Error: Biaya produksi tidak boleh negatif.")
			fmt.Print("Input ulang: ")
			fmt.Scanln(&biayaProduksi)
		}

		pendapatan = beratKg * hargaJualPerKg
		keuntungan = pendapatan - biayaProduksi

		totalPendapatan = totalPendapatan + pendapatan
		totalBiaya = totalBiaya + biayaProduksi
		totalKeuntungan = totalKeuntungan + keuntungan

		fmt.Println("")
		fmt.Println("Hasil Data ke-", jumlahData, "(", jenisHasilPanen, "-", kualitasProduk, "):")
		fmt.Println("  Pendapatan     : Rp", pendapatan)
		fmt.Println("  Biaya Produksi : Rp", biayaProduksi)

		if keuntungan > 0 {
			fmt.Println("  Status         : UNTUNG (Rp", keuntungan, ")")
		} else if keuntungan == 0 {
			fmt.Println("  Status         : BALIK MODAL (Rp 0)")
		} else {
			fmt.Println("  Status         : RUGI (Rp", -keuntungan, ")")
		}

		fmt.Println("")
		fmt.Print("Mau input data hasil panen yang lain lagi? (ya/tidak): ")
		fmt.Scanln(&lanjut)
	}

	fmt.Println("")
	fmt.Println("==========================================")
	fmt.Println("        REKAP TOTAL HASIL PERTANIAN")
	fmt.Println("==========================================")
	fmt.Println("Jumlah Data      :", jumlahData)
	fmt.Println("Total Pendapatan : Rp", totalPendapatan)
	fmt.Println("Total Biaya      : Rp", totalBiaya)

	if totalKeuntungan > 0 {
		fmt.Println("Total Keuntungan : UNTUNG Rp", totalKeuntungan)
	} else if totalKeuntungan == 0 {
		fmt.Println("Total Keuntungan : BALIK MODAL Rp 0")
	} else {
		fmt.Println("Total Kerugian   : RUGI Rp", -totalKeuntungan)
	}
	fmt.Println("==========================================")
}
