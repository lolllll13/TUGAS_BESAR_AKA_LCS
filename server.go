package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var genManusia string
var genSimpanse string

type Hasil struct {
	N          int     `json:"n"`
	Kasus      string  `json:"kasus"`
	IteratifNs float64 `json:"iteratif_ns"`
	RekursifNs float64 `json:"rekursif_ns"`
	PanjangLCS int     `json:"panjang_lcs"`
}

func cariGenTerpanjang(data []DNARecord) string {
	terpanjang := ""
	for _, d := range data {
		if len(d.Sequence) > len(terpanjang) {
			terpanjang = d.Sequence
		}
	}
	return terpanjang
}

func buatInput(kasus string, n int) (string, string) {
	if kasus == "best" {
		return genManusia[:n], genManusia[:n]
	}
	if kasus == "worst" {
		return strings.Repeat("A", n), strings.Repeat("C", n)
	}
	return genManusia[:n], genSimpanse[:n]
}

func ukurWaktu(algoritma func(string, string) (int, string), x string, y string) (float64, int) {
	runtime.GC() 

	panjang := 0
	ulangan := 0
	mulai := time.Now()

	for time.Since(mulai) < 200*time.Millisecond || ulangan < 3 {
		panjang, _ = algoritma(x, y)
		ulangan++
	}

	total := time.Since(mulai).Nanoseconds()
	rataRata := float64(total) / float64(ulangan)
	return rataRata, panjang
}

func handlerLCS(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.URL.Query().Get("n"))
	algoritma := r.URL.Query().Get("algoritma")
	kasus := r.URL.Query().Get("kasus")

	if err != nil || n < 1 || n > 10000 {
		http.Error(w, "n harus angka 1 sampai 10000", http.StatusBadRequest)
		return
	}

	x, y := buatInput(kasus, n)
	hasil := Hasil{N: n, Kasus: kasus, IteratifNs: -1, RekursifNs: -1}

	if algoritma == "iteratif" || algoritma == "keduanya" {
		hasil.IteratifNs, hasil.PanjangLCS = ukurWaktu(LCSIterative, x, y)
	}
	if algoritma == "rekursif" || algoritma == "keduanya" {
		hasil.RekursifNs, hasil.PanjangLCS = ukurWaktu(LCSRecursive, x, y)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(hasil)
}

func JalankanServer() {
	manusia, err := LoadDataset("dataset/human.txt")
	if err != nil {
		fmt.Println("Gagal membaca dataset human:", err)
		return
	}
	simpanse, err := LoadDataset("dataset/chimpanzee.txt")
	if err != nil {
		fmt.Println("Gagal membaca dataset chimpanzee:", err)
		return
	}

	genManusia = cariGenTerpanjang(manusia)
	genSimpanse = cariGenTerpanjang(simpanse)
	fmt.Println("Panjang gen manusia :", len(genManusia))
	fmt.Println("Panjang gen simpanse:", len(genSimpanse))

	http.HandleFunc("/api/lcs", handlerLCS)            // data json
	http.Handle("/", http.FileServer(http.Dir("web"))) // halaman web

	fmt.Println("Server jalan di http://localhost:8080")
	fmt.Println("Dari HP (Wi-Fi sama): http://<IP laptop>:8080  (cek IP dengan perintah ipconfig)")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server gagal jalan:", err)
	}
}
