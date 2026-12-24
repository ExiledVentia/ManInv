package main

import "fmt"

const NMAX int = 100

type Data struct {
	kode, nama, kategori string
	harga, kuota         int
}

type tabData [NMAX]Data

/*
I.S. : T dan n sembarang
F.S. : T terisi 4 data awal, n = 4
*/
func isiAwal(T *tabData, n *int) {
	T[0].kode = "K01"
	T[0].nama = "Basket"
	T[0].kategori = "Olahraga"
	T[0].harga = 50000
	T[0].kuota = 20
	T[1].kode = "K02"
	T[1].nama = "Robotika"
	T[1].kategori = "Akademik"
	T[1].harga = 150000
	T[1].kuota = 15
	T[2].kode = "K03"
	T[2].nama = "Paduan_Suara"
	T[2].kategori = "Seni"
	T[2].harga = 75000
	T[2].kuota = 25
	T[3].kode = "K04"
	T[3].nama = "Fotografi"
	T[3].kategori = "Seni"
	T[3].harga = 100000
	T[3].kuota = 10
	*n = 4
}

/*
I.S. : -
F.S. : menu utama tampil di layar
*/
func tampilMenu() {
	fmt.Println("+==============================================+")
	fmt.Println("|        SISTEM MANAJEMEN DATA KEGIATAN        |")
	fmt.Println("+==============================================+")
	fmt.Println("|  1. Tambah Data        5. Urutkan Data       |")
	fmt.Println("|  2. Ubah Data          6. Tampilkan Data     |")
	fmt.Println("|  3. Hapus Data         7. Proses Pendaftaran |")
	fmt.Println("|  4. Cari Data          0. Keluar             |")
	fmt.Println("+==============================================+")
}

/*
I.S. : T berisi n data
F.S. : seluruh data tampil dalam bentuk tabel, atau pesan jika data kosong
*/
func tampil(T tabData, n int) {
	var i int
	if n == 0 {
		fmt.Println("Data kosong")
	} else {
		fmt.Println("+-----+--------+--------------+------------+------------+--------+")
		fmt.Printf("| %-3s | %-6s | %-12s | %-10s | %10s | %6s |\n", "No", "Kode", "Nama", "Kategori", "Harga", "Kuota")
		fmt.Println("+-----+--------+--------------+------------+------------+--------+")
		i = 0
		for i < n {
			fmt.Printf("| %-3d | %-6s | %-12s | %-10s | %10d | %6d |\n", i+1, T[i].kode, T[i].nama, T[i].kategori, T[i].harga, T[i].kuota)
			i = i + 1
		}
		fmt.Println("+-----+--------+--------------+------------+------------+--------+")
	}
}

/*
I.S. : T berisi n data
F.S. : mengembalikan indeks data dengan kode X, atau -1 jika tidak ditemukan (sequential search)
*/
func seqSearch(T tabData, n int, X string) int {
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

/*
I.S. : T berisi n data yang terurut membesar berdasarkan kode
F.S. : mengembalikan indeks data dengan kode X, atau -1 jika tidak ditemukan (binary search)
*/
func binarySearch(T tabData, n int, X string) int {
	var found int = -1
	var med int
	var kr int = 0
	var kn int = n - 1
	for kr <= kn && found == -1 {
		med = (kr + kn) / 2
		if X < T[med].kode {
			kn = med - 1
		} else if X > T[med].kode {
			kr = med + 1
		} else {
			found = med
		}
	}
	return found
}

/*
I.S. : T berisi n data
F.S. : T terurut berdasarkan harga, membesar jika naik = true, mengecil jika naik = false (selection sort)
*/
func selectionSort(T *tabData, n int, naik bool) {
	var t Data
	var i, j, idx int
	i = 1
	for i <= n-1 {
		idx = i - 1
		j = i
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

/*
I.S. : T berisi n data
F.S. : T terurut berdasarkan kode, membesar jika naik = true, mengecil jika naik = false (insertion sort)
*/
func insertionSort(T *tabData, n int, naik bool) {
	var temp Data
	var i, j int
	i = 1
	for i <= n-1 {
		j = i
		temp = T[j]
		for j > 0 && ((naik && temp.kode < T[j-1].kode) || (!naik && temp.kode > T[j-1].kode)) {
			T[j] = T[j-1]
			j = j - 1
		}
		T[j] = temp
		i = i + 1
	}
}

/*
I.S. : T berisi n data, n <= NMAX
F.S. : satu data baru ditambahkan dan n bertambah 1; ditolak jika array penuh, kode sudah ada, atau angka negatif
*/
func tambah(T *tabData, n *int) {
	var d Data
	if *n >= NMAX {
		fmt.Println("Data penuh, kapasitas maksimal", NMAX)
	} else {
		fmt.Print("Kode               : ")
		fmt.Scan(&d.kode)
		if seqSearch(*T, *n, d.kode) != -1 {
			fmt.Println("Kode", d.kode, "sudah terdaftar")
		} else {
			fmt.Print("Nama (tanpa spasi) : ")
			fmt.Scan(&d.nama)
			fmt.Print("Kategori           : ")
			fmt.Scan(&d.kategori)
			fmt.Print("Harga              : ")
			fmt.Scan(&d.harga)
			fmt.Print("Kuota              : ")
			fmt.Scan(&d.kuota)
			if d.harga < 0 || d.kuota < 0 {
				fmt.Println("Harga dan kuota tidak boleh negatif")
			} else {
				T[*n] = d
				*n = *n + 1
				fmt.Println("Data berhasil ditambahkan")
			}
		}
	}
}

/*
I.S. : T berisi n data
F.S. : data dengan kode yang dicari diperbarui, atau pesan gagal jika tidak ditemukan
*/
func ubah(T *tabData, n int) {
	var kode string
	var idx int
	fmt.Print("Kode data yang diubah : ")
	fmt.Scan(&kode)
	idx = seqSearch(*T, n, kode)
	if idx == -1 {
		fmt.Println("Data dengan kode", kode, "tidak ditemukan")
	} else {
		fmt.Print("Nama baru     : ")
		fmt.Scan(&T[idx].nama)
		fmt.Print("Kategori baru : ")
		fmt.Scan(&T[idx].kategori)
		fmt.Print("Harga baru    : ")
		fmt.Scan(&T[idx].harga)
		fmt.Print("Kuota baru    : ")
		fmt.Scan(&T[idx].kuota)
		fmt.Println("Data berhasil diubah")
	}
}

/*
I.S. : T berisi n data
F.S. : data dengan kode yang dicari terhapus (elemen digeser) dan n berkurang 1, atau pesan gagal jika tidak ditemukan
*/
func hapus(T *tabData, n *int) {
	var kode string
	var idx, i int
	fmt.Print("Kode data yang dihapus : ")
	fmt.Scan(&kode)
	idx = seqSearch(*T, *n, kode)
	if idx == -1 {
		fmt.Println("Data dengan kode", kode, "tidak ditemukan")
	} else {
		i = idx
		for i < *n-1 {
			T[i] = T[i+1]
			i = i + 1
		}
		*n = *n - 1
		fmt.Println("Data berhasil dihapus")
	}
}

/*
I.S. : T berisi n data
F.S. : data hasil pencarian tampil, atau pesan gagal jika tidak ditemukan
*/
func cari(T tabData, n int) {
	var pilih, idx int
	var kode string
	var hasil tabData
	fmt.Println("1. Sequential Search (kode)")
	fmt.Println("2. Binary Search (kode)")
	fmt.Print("Pilih : ")
	fmt.Scan(&pilih)
	if pilih == 1 || pilih == 2 {
		fmt.Print("Kode : ")
		fmt.Scan(&kode)
		if pilih == 1 {
			idx = seqSearch(T, n, kode)
		} else {
			insertionSort(&T, n, true)
			idx = binarySearch(T, n, kode)
		}
		if idx == -1 {
			fmt.Println("Data dengan kode", kode, "tidak ditemukan")
		} else {
			hasil[0] = T[idx]
			tampil(hasil, 1)
		}
	} else {
		fmt.Println("Pilihan tidak valid")
	}
}

/*
I.S. : T berisi n data
F.S. : T terurut sesuai pilihan algoritma dan arah urutan, lalu ditampilkan
*/
func urutkan(T *tabData, n int) {
	var algo, arah int
	fmt.Println("1. Selection Sort (harga)")
	fmt.Println("2. Insertion Sort (kode)")
	fmt.Print("Pilih : ")
	fmt.Scan(&algo)
	fmt.Println("1. Menaik")
	fmt.Println("2. Menurun")
	fmt.Print("Pilih : ")
	fmt.Scan(&arah)
	if (algo == 1 || algo == 2) && (arah == 1 || arah == 2) {
		if algo == 1 {
			selectionSort(T, n, arah == 1)
		} else {
			insertionSort(T, n, arah == 1)
		}
		fmt.Println("Data berhasil diurutkan")
		tampil(*T, n)
	} else {
		fmt.Println("Pilihan tidak valid")
	}
}

/*
I.S. : T berisi n data
F.S. : kuota data terpilih berkurang sebesar jumlah, total biaya tampil; ditolak jika kode tidak ada atau kuota tidak cukup
*/
func proses(T *tabData, n int) {
	var kode string
	var idx, jumlah int
	fmt.Print("Kode data : ")
	fmt.Scan(&kode)
	idx = seqSearch(*T, n, kode)
	if idx == -1 {
		fmt.Println("Data dengan kode", kode, "tidak ditemukan")
	} else {
		fmt.Print("Jumlah    : ")
		fmt.Scan(&jumlah)
		if jumlah <= 0 {
			fmt.Println("Jumlah harus lebih dari 0")
		} else if jumlah > T[idx].kuota {
			fmt.Println("Kuota tidak cukup, tersisa", T[idx].kuota)
		} else {
			T[idx].kuota = T[idx].kuota - jumlah
			fmt.Println("Berhasil. Total biaya:", jumlah*T[idx].harga, "| Sisa kuota:", T[idx].kuota)
		}
	}
}

func main() {
	var T tabData
	var n, pilih int
	isiAwal(&T, &n)
	pilih = -1
	for pilih != 0 {
		fmt.Println()
		tampilMenu()
		fmt.Print("Pilih menu : ")
		fmt.Scan(&pilih)
		fmt.Println()
		if pilih == 1 {
			tambah(&T, &n)
		} else if pilih == 2 {
			ubah(&T, n)
		} else if pilih == 3 {
			hapus(&T, &n)
		} else if pilih == 4 {
			cari(T, n)
		} else if pilih == 5 {
			urutkan(&T, n)
		} else if pilih == 6 {
			tampil(T, n)
		} else if pilih == 7 {
			proses(&T, n)
		} else if pilih == 0 {
			fmt.Println("Terima kasih.")
		} else {
			fmt.Println("Menu tidak valid")
		}
	}
}
