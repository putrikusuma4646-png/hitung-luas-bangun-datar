package main

import "fmt"

// Fungsi input angka yang aman
func getNumber(prompt string) float64 {
	var x float64
	for {
		fmt.Print(prompt)
		_, err := fmt.Scan(&x)

		if err != nil {
			fmt.Println("[!] Input harus berupa angka!")
			fmt.Scanf("%s") // buang input salah
			continue
		}

		if x <= 0 {
			fmt.Println("[!] Nilai harus lebih dari 0!")
			continue
		}

		return x
	}
}

func main() {
	for {

		// =======================
		// MENU BANGUN DATAR
		// =======================
		fmt.Println("\n======================================")
		fmt.Println("SELAMAT DATANG DI PROGRAM HITUNG LUAS BANGUN DATAR")
		fmt.Println("======================================")
		fmt.Println(" [1] Persegi Panjang")
		fmt.Println(" [2] Persegi")
		fmt.Println(" [3] Segitiga")
		fmt.Println(" [4] Lingkaran")
		fmt.Println(" [5] Jajar Genjang")
		fmt.Println(" [6] Belah Ketupat")
		fmt.Println(" [7] Layang-Layang")
		fmt.Println(" [8] Trapesium")
		fmt.Println("======================================")

		// Input pilihan bentuk — aman
		var pilih int
		for {
			fmt.Print("Pilih bangun (1–8): ")
			_, err := fmt.Scan(&pilih)

			if err != nil {
				fmt.Println("[!] Pilihan harus berupa angka!")
				fmt.Scanf("%s") // buang token salah
				continue
			}

			if pilih < 1 || pilih > 8 {
				fmt.Println("[!] Pilihan hanya 1 sampai 8!")
				continue
			}

			break
		}

		fmt.Println("--------------------------------------")

		// =======================
		// PILIHAN SATUAN
		// =======================
		fmt.Println("\nPilih satuan panjang:")
		fmt.Println(" [1] mm")
		fmt.Println(" [2] cm")
		fmt.Println(" [3] m")

		var pilihSatuan int
		satuan := ""

		for {
			fmt.Print("Pilih satuan (1–3): ")
			_, err := fmt.Scan(&pilihSatuan)

			if err != nil {
				fmt.Println("[!] Input harus berupa angka!")
				fmt.Scanf("%s")
				continue
			}

			if pilihSatuan == 1 {
				satuan = "mm"
			} else if pilihSatuan == 2 {
				satuan = "cm"
			} else if pilihSatuan == 3 {
				satuan = "m"
			} else {
				fmt.Println("[!] Pilihan harus 1–3!")
				continue
			}
			break
		}

		// =======================
		// PERHITUNGAN
		// =======================
		var hasil float64

		if pilih == 1 {
			fmt.Println(">> PERSEGI PANJANG")
			p := getNumber("Masukkan panjang (" + satuan + "): ")
			l := getNumber("Masukkan lebar   (" + satuan + "): ")
			hasil = p * l

		} else if pilih == 2 {
			fmt.Println(">> PERSEGI")
			s := getNumber("Masukkan sisi    (" + satuan + "): ")
			hasil = s * s

		} else if pilih == 3 {
			fmt.Println(">> SEGITIGA")
			a := getNumber("Masukkan alas    (" + satuan + "): ")
			t := getNumber("Masukkan tinggi  (" + satuan + "): ")
			hasil = 0.5 * a * t

		} else if pilih == 4 {
			fmt.Println(">> LINGKARAN")
			r := getNumber("Masukkan jari-jari (" + satuan + "): ")
			hasil = 3.14 * r * r

		} else if pilih == 5 {
			fmt.Println(">> JAJAR GENJANG")
			a := getNumber("Masukkan alas     (" + satuan + "): ")
			t := getNumber("Masukkan tinggi   (" + satuan + "): ")
			hasil = a * t

		} else if pilih == 6 {
			fmt.Println(">> BELAH KETUPAT")
			d1 := getNumber("Masukkan diagonal 1 (" + satuan + "): ")
			d2 := getNumber("Masukkan diagonal 2 (" + satuan + "): ")
			hasil = 0.5 * d1 * d2

		} else if pilih == 7 {
			fmt.Println(">> LAYANG-LAYANG")
			d1 := getNumber("Masukkan diagonal 1 (" + satuan + "): ")
			d2 := getNumber("Masukkan diagonal 2 (" + satuan + "): ")
			hasil = 0.5 * d1 * d2

		} else if pilih == 8 {
			fmt.Println(">> TRAPESIUM")
			a := getNumber("Masukkan sisi atas  (" + satuan + "): ")
			b := getNumber("Masukkan sisi bawah (" + satuan + "): ")
			t := getNumber("Masukkan tinggi     (" + satuan + "): ")
			hasil = 0.5 * (a + b) * t
		}

		// =======================
		// OUTPUT
		// =======================
		fmt.Println("--------------------------------------")
		fmt.Printf(">> Hasil luas = %.2f %s²\n", hasil, satuan)
		fmt.Println("--------------------------------------")

		var ulang string
		for {
			fmt.Print("Hitung lagi? (y/n): ")
			fmt.Scan(&ulang)

			if ulang == "y" || ulang == "Y" {
				break // lanjut ke perulangan berikutnya
			} else if ulang == "n" || ulang == "N" {
				fmt.Println("Terima kasih telah menggunakan program kami.")
				return
			} else {
				fmt.Println("[!] Input harus 'y' atau 'n'!")
			}
		}

	}
}
