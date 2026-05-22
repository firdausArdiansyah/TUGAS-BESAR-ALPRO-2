package main

import (
	"fmt"
)

const NMAX = 100

type Akun struct {
	Layanan   string
	Email     string
	KataSandi string
	TglUpdate string
	WaktuInp  int
}

type TabAkun [NMAX]Akun

var dataAkun TabAkun
var banyakAkun int
var counterInput int

func cetakHeader() {
	fmt.Println("*** ----------------------------------- ***")
	fmt.Println("*** Aplikasi SecurePass               ***")
	fmt.Println("*** Kelompok: Ismail, Galang, Firdaus ***")
	fmt.Println("*** Algoritma Pemrograman 2      ***")
	fmt.Println("*** ----------------------------------- ***")
}

func TambahAkun(T *TabAkun, n *int, counter *int) {
	if *n < NMAX {
		fmt.Println("\n--- Tambah Akun Baru ---")
		fmt.Print("Nama Layanan  : ")
		fmt.Scan(&T[*n].Layanan)
		fmt.Print("Email/User    : ")
		fmt.Scan(&T[*n].Email)
		fmt.Print("Kata Sandi    : ")
		fmt.Scan(&T[*n].KataSandi)
		fmt.Print("Tanggal (DD-MM-YYYY): ")
		fmt.Scan(&T[*n].TglUpdate)

		T[*n].WaktuInp = *counter
		*counter++
		*n++
		fmt.Println("Berhasil! Data akun tersimpan.")
	} else {
		fmt.Println("Kapasitas penyimpanan penuh!")
	}
}

func TampilData(T TabAkun, n int) {
	if n == 0 {
		fmt.Println("Belum ada data akun yang tersimpan.")
	} else {
		eel := 0
		for eel < n {
			fmt.Printf("%d. Layanan: %s | Email: %s | Sandi: %s | Update: %s\n",
				eel+1, T[eel].Layanan, T[eel].Email, T[eel].KataSandi, T[eel].TglUpdate)
			eel++
		}
	}
}

func SelectionSortLayananAsc(T *TabAkun, n int) {
	eel := 0
	for eel < n-1 {
		idxMin := eel
		j := eel + 1
		for j < n {
			if T[j].Layanan < T[idxMin].Layanan {
				idxMin = j
			}
			j++
		}
		temp := T[eel]
		T[eel] = T[idxMin]
		T[idxMin] = temp
		eel++
	}
}

func InsertionSortWaktuDesc(T *TabAkun, n int) {
	eel := 1
	for eel < n {
		temp := T[eel]
		j := eel - 1
		for j >= 0 && T[j].WaktuInp < temp.WaktuInp {
			T[j+1] = T[j]
			j--
		}
		T[j+1] = temp
		eel++
	}
}

func SequentialSearch(T TabAkun, n int, jebb_24 string) int {
	idx := -1
	eel := 0
	for eel < n && idx == -1 {
		if T[eel].Layanan == jebb_24 {
			idx = eel
		}
		eel++
	}
	return idx
}

func BinarySearch(T TabAkun, n int, jebb_24 string) int {
	kiri := 0
	kanan := n - 1
	idx := -1

	for kiri <= kanan && idx == -1 {
		tengah := (kiri + kanan) / 2
		if T[tengah].Layanan == jebb_24 {
			idx = tengah
		} else if T[tengah].Layanan < jebb_24 {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return idx
}

func UbahAkun(T *TabAkun, n int) {
	var jebb_24 string
	fmt.Print("\nMasukkan Nama Layanan yang ingin diubah: ")
	fmt.Scan(&jebb_24)

	idx := SequentialSearch(*T, n, jebb_24)

	if idx != -1 {
		fmt.Println("Data ditemukan. Masukkan kredensial baru:")
		fmt.Print("Email/User Baru   : ")
		fmt.Scan(&T[idx].Email)
		fmt.Print("Kata Sandi Baru   : ")
		fmt.Scan(&T[idx].KataSandi)
		fmt.Print("Tanggal Baru      : ")
		fmt.Scan(&T[idx].TglUpdate)
		fmt.Println("Berhasil! Data akun diperbarui.")
	} else {
		fmt.Println("Data layanan tidak ditemukan.")
	}
}

func HapusAkun(T *TabAkun, n *int) {
	var jebb_24 string
	fmt.Print("\nMasukkan Nama Layanan yang ingin dihapus: ")
	fmt.Scan(&jebb_24)

	SelectionSortLayananAsc(T, *n)
	idx := BinarySearch(*T, *n, jebb_24)

	if idx != -1 {
		eel := idx
		for eel < *n-1 {
			T[eel] = T[eel+1]
			eel++
		}
		*n--
		fmt.Println("Berhasil! Data akun dihapus.")
	} else {
		fmt.Println("Data layanan tidak ditemukan.")
	}
}

func CekKekuatan(sandi string) string {
	panjang := 0
	for eel := range sandi {
		panjang = eel + 1
	}
	
	if panjang >= 8 {
		return "Kuat"
	}
	return "Lemah"
}

func TampilStatistik(T TabAkun, n int) {
	fmt.Println("\n--- Statistik SecurePass ---")
	fmt.Printf("Total Akun Tersimpan : %d akun\n", n)
	
	if n > 0 {
		fmt.Println("Klasifikasi Kekuatan Sandi:")
		eel := 0
		for eel < n {
			status := CekKekuatan(T[eel].KataSandi)
			fmt.Printf("- %s : %s\n", T[eel].Layanan, status)
			eel++
		}
	}
}

func main() {
	banyakAkun = 0
	counterInput = 1
	selesai := false
	var pilihan int
	var pause string


	cetakHeader()
	fmt.Print("\nPress x to continue...")
	for pause != "x" && pause != "X" {
		fmt.Scan(&pause)
	}
	fmt.Println()


	for !selesai {
		cetakHeader()
		fmt.Println("*** Menu Utama ***")
		fmt.Println("1. Tambah Akun")
		fmt.Println("2. Tampilkan Akun (Urut Alfabet - Ascending)")
		fmt.Println("3. Tampilkan Akun (Waktu Input Terbaru - Descending)")
		fmt.Println("4. Cari Akun")
		fmt.Println("5. Ubah Data Akun")
		fmt.Println("6. Hapus Data Akun")
		fmt.Println("7. Tampilkan Statistik")
		fmt.Println("0. Keluar")
		fmt.Println("----------------------")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			TambahAkun(&dataAkun, &banyakAkun, &counterInput)
		} else if pilihan == 2 {
			SelectionSortLayananAsc(&dataAkun, banyakAkun)
			fmt.Println("\n--- Data Akun (A-Z) ---")
			TampilData(dataAkun, banyakAkun)
		} else if pilihan == 3 {
			InsertionSortWaktuDesc(&dataAkun, banyakAkun)
			fmt.Println("\n--- Data Akun (Terbaru) ---")
			TampilData(dataAkun, banyakAkun)
		} else if pilihan == 4 {
			var jebb_24 string
			fmt.Print("\nMasukkan Nama Layanan: ")
			fmt.Scan(&jebb_24)
			idx := SequentialSearch(dataAkun, banyakAkun, jebb_24)
			if idx != -1 {
				fmt.Printf("Ditemukan! Layanan: %s | Email: %s | Sandi: %s | Update: %s\n\n",
					dataAkun[idx].Layanan, dataAkun[idx].Email, dataAkun[idx].KataSandi, dataAkun[idx].TglUpdate)
			} else {
				fmt.Println("Data tidak ditemukan.\n")
			}
		} else if pilihan == 5 {
			UbahAkun(&dataAkun, banyakAkun)
			fmt.Println()
		} else if pilihan == 6 {
			HapusAkun(&dataAkun, &banyakAkun)
			fmt.Println()
		} else if pilihan == 7 {
			TampilStatistik(dataAkun, banyakAkun)
			fmt.Println()
		} else if pilihan == 0 {
			selesai = true
			fmt.Println("\nMenutup aplikasi... Terima kasih!")
		} else {
			fmt.Println("Pilihan tidak valid, silakan coba lagi.\n")
		}
	}
}