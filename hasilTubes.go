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

// nyari data sesuai pilihah, 1 = nama, 2 = merek, 3 = kategori.
func seqSearchBidang(T tabProduk, n int, bidang int, X string, hasil *tabProduk) int {
	var i, m int
	m = 0
	i = 0
	for i < n {
		if (bidang == 1 && T[i].nama == X) ||
			(bidang == 2 && T[i].merek == X) ||
			(bidang == 3 && T[i].kategori == X) {
			(*hasil)[m] = T[i]
			m = m + 1
		}
		i = i + 1
	}
	return m
}

func binSearchNama(T tabProduk, n int, X string) int {
	var found int = -1
	var med int
	left := 0
	right := n - 1
	for left <= right && found == -1 {
		med = (left + right) / 2
		if X < T[med].nama {
			right = med - 1
		} else if X > T[med].nama {
			left = med + 1
		} else {
			found = med
		}
	}
	return found
}

func selSortHarga(T *tabProduk, n int, naik bool) {
	var t produk
	var idx int
	i := 1
	for i <= n-1 {
		idx = i - 1
		j := i
		for j < n {
			if (naik && T[idx].harga > T[j].harga) || (!naik && T[idx].harga < T[j].harga) {
				idx = j
			}
			j = j + 1
		}
		t = T[idx]
		T[idx] = T[i-1]
		T[i-1] = t
		i = i + 1
	}
}

func insSortNama(T *tabProduk, n int, naik bool) {
	var temp produk
	i := 1
	for i <= n-1 {
		j := i
		temp = T[j]
		for j > 0 && ((naik && temp.nama < T[j-1].nama) || (!naik && temp.nama > T[j-1].nama)) {
			T[j] = T[j-1]
			j = j - 1
		}
		T[j] = temp
		i = i + 1
	}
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

// fungsi jual buat nurunin stok (fitur tambahan yng transaksi)
func jual(T *tabProduk, n int, tr *tabTransaksi, nt *int) {
	var kode string
	var idx, jumlah int
	fmt.Print("Kode produk : ")
	fmt.Scan(&kode)
	idx = seqSearchKode(*T, n, kode)
	if idx == -1 {
		fmt.Println("Produk dengan kode", kode, "tidak ditemukan")
	} else {
		fmt.Print("Jumlah beli : ")
		fmt.Scan(&jumlah)
		if jumlah <= 0 {
			fmt.Println("Jumlah harus lebih dari 0")
		} else if jumlah > T[idx].stok {
			fmt.Println("Stok tidak cukup, tersisa", T[idx].stok, "| Transaksi ditolak")
		} else if *nt >= nmax {
			fmt.Println("Riwayat transaksi penuh, kapasitas maksimal", nmax)
		} else {
			T[idx].stok = T[idx].stok - jumlah
			tr[*nt].kode = T[idx].kode
			tr[*nt].nama = T[idx].nama
			tr[*nt].jumlah = jumlah
			tr[*nt].total = jumlah * T[idx].harga
			*nt = *nt + 1
			fmt.Println("Transaksi berhasil. Total bayar:", jumlah*T[idx].harga,
				"| Sisa stok:", T[idx].stok)
		}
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