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
	fmt.Println("+==============================================+")
	fmt.Println("|       SISTEM MANAJEMEN INVENTARIS TOKO       |")
	fmt.Println("|                  ELEKTRONIK                  |")
	fmt.Println("|==============================================|")
	fmt.Println("|  1. Tambah Produk      6. Urutkan Harga      |")
	fmt.Println("|  2. Edit Produk        7. Urutkan Nama       |")
	fmt.Println("|  3. Hapus Produk       8. Jual Produk        |")
	fmt.Println("|  4. Cari Produk        9. Lihat Transaksi    |")
	fmt.Println("|  5. Tampilkan Produk   0. Keluar             |")
	fmt.Println("+==============================================+")
}

func tampil(T tabProduk, n int) {
	var i, totalStok int
	if n == 0 {
		fmt.Println("Data produk kosong")
	} else {
		fmt.Println("+-----+-------+----------------+------------+--------------+------------+--------+")
		fmt.Printf("| %-3s | %-5s | %-14s | %-10s | %-12s | %10s | %6s |\n",
			"No", "Kode", "Nama", "Merek", "Kategori", "Harga", "Stok")
		fmt.Println("+-----+-------+----------------+------------+--------------+------------+--------+")
		i = 0
		totalStok = 0
		for i < n {
			fmt.Printf("| %-3d | %-5s | %-14s | %-10s | %-12s | %10d | %6d |\n",
				i+1, T[i].kode, T[i].nama, T[i].merek, T[i].kategori, T[i].harga, T[i].stok)
			totalStok = totalStok + T[i].stok
			i = i + 1
		}
		fmt.Println("+-----+-------+----------------+------------+--------------+------------+--------+")
		fmt.Println("Jumlah jenis produk:", n, "| Total stok:", totalStok)
	}
}

func tampilTransaksi(tr tabTransaksi, nt int) {
	var i, totalPendapatan int
	if nt == 0 {
		fmt.Println("Belum ada transaksi")
	} else {
		fmt.Println("+-----+-------+----------------+---------+--------------+")
		fmt.Printf("| %-3s | %-5s | %-14s | %7s | %12s |\n",
			"No", "Kode", "Nama Produk", "Jumlah", "Total")
		fmt.Println("+-----+-------+----------------+---------+--------------+")
		i = 0
		totalPendapatan = 0
		for i < nt {
			fmt.Printf("| %-3d | %-5s | %-14s | %7d | %12d |\n",
				i+1, tr[i].kode, tr[i].nama, tr[i].jumlah, tr[i].total)
			totalPendapatan = totalPendapatan + tr[i].total
			i = i + 1
		}
		fmt.Println("+-----+-------+----------------+---------+--------------+")
		fmt.Println("Total pendapatan:", totalPendapatan)
	}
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

func cari(T tabProduk, n int) {
	var metode, bidang int
	var kata string
	var hasil tabProduk
	var m, idx int

	fmt.Println("1. Sequential Search (nama/merek/kategori)")
	fmt.Println("2. Binary Search (nama)")
	fmt.Print("Pilih metode : ")
	fmt.Scan(&metode)

	switch metode {
	case 1:
		fmt.Println("Cari berdasarkan: 1. Nama  2. Merek  3. Kategori")
		fmt.Print("Pilih bidang : ")
		fmt.Scan(&bidang)
		fmt.Print("Kata kunci   : ")
		fmt.Scan(&kata)
		switch bidang {
		case 1, 2, 3:
			m = seqSearchBidang(T, n, bidang, kata, &hasil)
			if m == 0 {
				fmt.Println("Data dengan kata kunci", kata, "tidak ditemukan")
			} else {
				tampil(hasil, m)
			}
		default:
			fmt.Println("Tidak valid")
		}
	case 2:
		fmt.Print("Nama produk : ")
		fmt.Scan(&kata)
		insSortNama(&T, n, true)
		idx = binSearchNama(T, n, kata)
		if idx == -1 {
			fmt.Println("Produk dengan nama", kata, "tidak ditemukan")
		} else {
			hasil[0] = T[idx]
			tampil(hasil, 1)
		}
	default:
		fmt.Println("Tidak valid")
	}
}

func urutkanHarga(T *tabProduk, n int) {
	var arah int
	fmt.Println("1. Naik")
	fmt.Println("2. Turun")
	fmt.Print("Pilih arah : ")
	fmt.Scan(&arah)
	switch arah {
	case 1:
		selSortHarga(T, n, true)
		fmt.Println("Data berhasil diurutkan berdasarkan harga")
		tampil(*T, n)
	case 2:
		selSortHarga(T, n, false)
		fmt.Println("Data berhasil diurutkan berdasarkan harga")
		tampil(*T, n)
	default:
		fmt.Println("Tidak valid")
	}
}

func urutkanNama(T *tabProduk, n int) {
	var arah int
	fmt.Println("1. Naik")
	fmt.Println("2. Turun")
	fmt.Print("Pilih arah : ")
	fmt.Scan(&arah)
	switch arah {
	case 1:
		insSortNama(T, n, true)
		fmt.Println("Data berhasil diurutkan berdasarkan nama")
		tampil(*T, n)
	case 2:
		insSortNama(T, n, false)
		fmt.Println("Data berhasil diurutkan berdasarkan nama")
		tampil(*T, n)
	default:
		fmt.Println("Tidak valid")
	}
}

func isiDummy(T *tabProduk, n *int) {
	T[0] = produk{"K01", "Laptop", "Asus", "Komputer", 8000000, 5}
	T[1] = produk{"K02", "Smartphone", "Samsung", "Komunikasi", 5000000, 10}
	T[2] = produk{"K03", "TV", "LG", "Hiburan", 4000000, 7}
	T[3] = produk{"K04", "Kulkas", "Sharp", "RumahTangga", 3000000, 4}
	*n = 4
}

func main() {
	var T tabProduk
	var tT tabTransaksi
	var n, nT, pilih int
	pilih = -1
	isiDummy(&T, &n)

	for pilih != 0 {
		fmt.Println()
		menuUtama()
		fmt.Print("Pilih Menu: ")
		fmt.Scan(&pilih)
		fmt.Println()

		switch pilih {
		case 1:
			tambah(&T, &n)
		case 2:
			ubah(&T, n)
		case 3:
			hapus(&T, &n)
		case 4:
			cari(T, n)
		case 5:
			tampil(T, n)
		case 6:
			urutkanHarga(&T, n)
		case 7:
			urutkanNama(&T, n)
		case 8:
			jual(&T, n, &tT, &nT)
		case 9:
			tampilTransaksi(tT, nT)
		case 0:
			return
		default:
			fmt.Println("Menu tidak valid")
		}
	}
}