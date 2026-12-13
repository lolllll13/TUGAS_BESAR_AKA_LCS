package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Batas ukuran input n (sesuai deskripsi tugas: 1 sampai 10000).
const batasBawah = 1
const batasAtas = 10000

// Gen yang dipakai untuk pengujian. Diisi SEKALI saat server menyala,
// supaya dataset tidak dibaca ulang setiap kali ada permintaan.
var genManusia string
var genSimpanse string

// Kunci supaya hanya SATU pengukuran yang berjalan pada satu waktu.
// Kalau dua pengukuran jalan bersamaan, keduanya rebutan CPU (waktunya jadi
// tidak akurat) dan memorinya bisa habis (satu tabel n = 10000 ≈ 800 MB).
var kunciPengukuran sync.Mutex

// Bentuk jawaban JSON (sesuai kontrak yang sudah disepakati).
// Tulisan `json:"..."` adalah nama kolom di JSON.
// Nilai -1 artinya algoritma itu tidak dijalankan (tidak dipilih user).
type HasilLCS struct {
	N          int     `json:"n"`
	IteratifNs float64 `json:"iteratif_ns"`
	RekursifNs float64 `json:"rekursif_ns"`
	PanjangLCS int     `json:"panjang_lcs"`
}

// cariGenTerpanjang mengembalikan sekuens terpanjang dari daftar gen.
// Di dataset ini, gen terpanjang manusia dan simpanse sama-sama 18921 huruf
// dan sama-sama kelas 0 (keputusan Fase 1.3).
func cariGenTerpanjang(daftar []DNARecord) string {
	terpanjang := ""
	for _, gen := range daftar {
		if len(gen.Sequence) > len(terpanjang) {
			terpanjang = gen.Sequence
		}
	}
	return terpanjang
}

// ukurWaktu menjalankan satu fungsi LCS berulang-ulang sampai total waktunya
// minimal 100 ms (paling sedikit 1 kali), lalu mengembalikan:
//   - rata-rata waktu SATU kali jalan, dalam nanodetik
//   - panjang LCS
//
// Kenapa diulang? Untuk n kecil, satu kali jalan hanya ±1 mikrodetik,
// terlalu cepat untuk diukur dengan akurat. Untuk n besar (mis. 10000),
// satu kali jalan sudah lebih dari 100 ms, jadi cukup 1 kali.
//
// Parameter fungsiLCS boleh diisi LCSIterative atau LCSRecursive, karena
// keduanya punya bentuk yang sama: menerima (string, string), mengembalikan (int, string).
func ukurWaktu(fungsiLCS func(string, string) (int, string), x string, y string) (float64, int) {
	ulangan := 0
	panjang := 0

	mulai := time.Now()
	for {
		panjang, _ = fungsiLCS(x, y)
		ulangan++

		if time.Since(mulai) >= 100*time.Millisecond {
			break
		}
	}
	total := time.Since(mulai).Nanoseconds()

	rataRata := float64(total) / float64(ulangan)
	return rataRata, panjang
}

// handlerLCS menjawab alamat /api/lcs?n=500&algoritma=keduanya
func handlerLCS(w http.ResponseWriter, r *http.Request) {

	// 1. Ambil n dari alamat, lalu ubah dari teks ("500") menjadi angka (500).
	teksN := r.URL.Query().Get("n")
	n, err := strconv.Atoi(teksN)

	// 2. Tolak n yang bukan angka atau di luar batas.
	if err != nil || n < batasBawah || n > batasAtas {
		http.Error(w, "n harus berupa angka 1 sampai 10000", http.StatusBadRequest)
		return
	}

	// 3. Ambil pilihan algoritma dan tolak kalau isinya aneh.
	algoritma := r.URL.Query().Get("algoritma")
	if algoritma != "iteratif" && algoritma != "rekursif" && algoritma != "keduanya" {
		http.Error(w, "algoritma harus iteratif, rekursif, atau keduanya", http.StatusBadRequest)
		return
	}

	// 4. Potong n huruf pertama dari kedua gen.
	x := genManusia[:n]
	y := genSimpanse[:n]

	// 5. Jalankan algoritma yang dipilih. Pasang kunci dulu supaya tidak ada
	//    pengukuran lain yang jalan bersamaan; kunci dibuka lagi setelah selesai.
	hasil := HasilLCS{N: n, IteratifNs: -1, RekursifNs: -1}

	kunciPengukuran.Lock()
	if algoritma == "iteratif" || algoritma == "keduanya" {
		hasil.IteratifNs, hasil.PanjangLCS = ukurWaktu(LCSIterative, x, y)
	}
	if algoritma == "rekursif" || algoritma == "keduanya" {
		hasil.RekursifNs, hasil.PanjangLCS = ukurWaktu(LCSRecursive, x, y)
	}
	kunciPengukuran.Unlock()

	// 6. Kirim hasil ke browser dalam bentuk JSON.
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(hasil)
}

// JalankanServer dipanggil dari main.go kalau program dijalankan dengan: go run . server
func JalankanServer() {

	// Baca dataset sekali saja di awal.
	manusia, err := LoadDataset("dataset/human.txt")
	if err != nil {
		log.Fatal("Gagal membaca dataset human: ", err)
	}
	simpanse, err := LoadDataset("dataset/chimpanzee.txt")
	if err != nil {
		log.Fatal("Gagal membaca dataset chimpanzee: ", err)
	}

	genManusia = cariGenTerpanjang(manusia)
	genSimpanse = cariGenTerpanjang(simpanse)
	fmt.Println("Panjang gen manusia :", len(genManusia))
	fmt.Println("Panjang gen simpanse:", len(genSimpanse))

	// Daftarkan alamat yang dilayani server.
	//   /api/lcs -> dijawab oleh handlerLCS (data JSON)
	//   /        -> file-file di folder "web" (halaman frontend, index.html)
	http.HandleFunc("/api/lcs", handlerLCS)
	http.Handle("/", http.FileServer(http.Dir("web")))

	fmt.Println("Server jalan. Buka aplikasi di: http://localhost:8080")
	fmt.Println("Tekan Ctrl+C untuk mematikan server.")

	// Menyalakan server. Baris ini tidak pernah selesai selama server menyala.
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
