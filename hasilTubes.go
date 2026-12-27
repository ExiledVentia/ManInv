package main

import (
	"fmt"
)

const nmax int = 100
type produk struct {
	kode, nama, merek, kategori string
	harga, stok                 int
}
type tabProduk [nmax]produk

type transaksi struct {
	kode, nama    string
	jumlah, total int
}
type tabTransaksi [nmax]transaksi

func menuUtama() {
	fmt.Println("$==============================================$")
	fmt.Println("|       SISTEM MANAJEMEN INVENTARIS TOKO       |")
	fmt.Println("|                  ELEKTRONIK                  |")
	fmt.Println("|==============================================|")
	fmt.Println("|  1. Tambah Produk      6. Urutkan Harga      |")
	fmt.Println("|  2. Edit Produk        7. Urutkan Nama       |")
	fmt.Println("|  3. Hapus Produk       8. Jual Produk        |")
	fmt.Println("|  4. Cari Produk        9. Lihat Transaksi    |")
	fmt.Println("|  5. Tampilkan Produk   0. Keluar             |")
	fmt.Println("$==============================================$")
}

// nyari produk menggunakan kode buat fungsi edit dan hapus biar tau yang mana yang dihapus (kode unik setiap produk)
func seqSearchKode(T tabProduk, n int, X string) int {
	var found int = -1
	var j int = 0
	for j < n && found == -1 {
		if T[j].kode == X {
			found = j
		}
		j = j + 1
	}
	return found
}

// fungsi CRUD bawah sini semua


func tambah(T *tabProduk, n *int) {
	var d produk
	if *n >= nmax {
		fmt.Println("Data penuh, kapasitas maksimal", nmax)
	} else {
		fmt.Print("Kode (tanpa spasi) : ")
		fmt.Scan(&d.kode)
		if d.kode == "" {
			fmt.Println("Kode tidak boleh kosong")
		} else if seqSearchKode(*T, *n, d.kode) != -1 {
			fmt.Println("Produk dengan kode", d.kode, "sudah terdaftar")
		} else {
			fmt.Print("Nama (tanpa spasi) : ")
			fmt.Scan(&d.nama)
			fmt.Print("Merek              : ")
			fmt.Scan(&d.merek)
			fmt.Print("Kategori           : ")
			fmt.Scan(&d.kategori)
			fmt.Print("Harga              : ")
			fmt.Scan(&d.harga)
			fmt.Print("Stok               : ")
			fmt.Scan(&d.stok)
			if d.harga < 0 || d.stok < 0 {
				fmt.Println("Harga dan stok tidak boleh negatif")
			} else {
				T[*n] = d
				*n = *n + 1
				fmt.Println("Produk berhasil ditambahkan")
			}
		}
	}
}

// variable new* buat nyimpen data input
// setelah diinput baru di ubah data asli
func ubah(T *tabProduk, n int) {
	var kode, newNama, newMerek, newKategori string
	var idx, newHarga, newStok int
	fmt.Print("Kode produk yang diubah : ")
	fmt.Scan(&kode)
	idx = seqSearchKode(*T, n, kode)
	if idx == -1 {
		fmt.Println("Produk dengan kode", kode, "tidak ditemukan")
	} else {
		fmt.Print("Nama baru     : ")
		fmt.Scan(&newNama)
		fmt.Print("Merek baru    : ")
		fmt.Scan(&newMerek)
		fmt.Print("Kategori baru : ")
		fmt.Scan(&newKategori)
		fmt.Print("Harga baru    : ")
		fmt.Scan(&newHarga)
		fmt.Print("Stok baru     : ")
		fmt.Scan(&newStok)
		if newHarga < 0 || newStok < 0 {
			fmt.Println("Harga dan stok tidak boleh negatif")
		} else {
			T[idx].nama = newNama
			T[idx].merek = newMerek
			T[idx].kategori = newKategori
			T[idx].harga = newHarga
			T[idx].stok = newStok
			fmt.Println("Produk berhasil diubah")
		}
	}
}

func hapus(T *tabProduk, n *int) {
	var kode string
	var idx, i int
	fmt.Print("Kode produk yang dihapus : ")
	fmt.Scan(&kode)
	idx = seqSearchKode(*T, *n, kode)
	if idx == -1 {
		fmt.Println("Produk dengan kode", kode, "tidak ditemukan")
	} else {
		i = idx
		for i < *n-1 {
			T[i] = T[i+1]
			i = i + 1
		}
		*n = *n - 1
		fmt.Println("Produk berhasil dihapus")
	}
}

func main() {
	var pilih int
	pilih = -1

	for pilih != 0 {
		fmt.Println()
		menuUtama()
		fmt.Print("Pilih Menu: ")
		fmt.Scan(&pilih)
		fmt.Println()

		switch pilih {
		case 1:
			fmt.Println("TEST")
			pilih = 0
		case 2:
			fmt.Println("TEST")
			pilih = 0
		case 3:
			fmt.Println("TEST")
			pilih = 0
		case 4:
			fmt.Println("TEST")
			pilih = 0
		case 5:
			fmt.Println("TEST")
			pilih = 0
		case 6:
			fmt.Println("TEST")
			pilih = 0
		case 7:
			fmt.Println("TEST")
			pilih = 0
		case 8:
			fmt.Println("TEST")
			pilih = 0
		case 9:
			fmt.Println("TEST")
			pilih = 0
		case 0:
			fmt.Println("TEST")
			pilih = 0
		default:
			fmt.Println("TEST")
			pilih = 0
		}
	}
}