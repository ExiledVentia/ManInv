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