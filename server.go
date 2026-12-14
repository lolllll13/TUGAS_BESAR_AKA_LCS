package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var genManusia string
var genSimpanse string

type Hasil struct {
	N int `json:"n"`
	Kasus string `json:"kasus"`
	IteratifNs int64 `json:"iteratif_ns"`
	RekursifNs int64 `json:"rekursif_ns"`
	PanjangLCS int `json:"panjang_lcs"`
}


func handler(w http.ResponseWriter, r *http.Request) {
	teks := r.URL.Query().Get("n")
	n, err := strconv.Atoi(teks)
	if err != nil || n < 1 || n > 10000 {
		http.Error(w, "n harus angka antara 1 hingga 10000", http.StatusBadRequest)
		return
	}
	x := genManusia[:n]
	y := genSimpanse[:n]
	kasus := r.URL.Query().Get("kasus")
	if (kasus == "best"){
		y = genManusia[:n]
	}else if (kasus == "worst"){	
		x = strings.Repeat("A", n)
		y = strings.Repeat("C", n)
	}	
	algoritma := r.URL.Query().Get("algoritma")
	var waktuIter int64 = -1
	waktuRek := int64(-1)
	panjang := 0
	if (algoritma == "iteratif" || algoritma == "keduanya") {	
	ulangan := 0
	mulai := time.Now()
	for time.Since(mulai) < 100*time.Millisecond {
		panjang,_ = LCSIterative(x, y)
		ulangan++
	}
	waktuIter = time.Since(mulai).Nanoseconds() / int64(ulangan)
	}
		if (algoritma == "rekursif" || algoritma == "keduanya") {	
	ulangan := 0
	mulai := time.Now()
	for time.Since(mulai) < 100*time.Millisecond {
		panjang,_ = LCSRecursive(x, y)
		ulangan++
	}
	waktuRek = time.Since(mulai).Nanoseconds() / int64(ulangan)
	}

	
	
	hasil := Hasil{
		N: n,
		Kasus: kasus,
	IteratifNs: waktuIter,
	RekursifNs: waktuRek,
	PanjangLCS: panjang,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(hasil)

}

func runServer() {
	fmt.Println("server jalan di: http://localhost:8080 ")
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
	for _, d := range manusia {
		if len(d.Sequence) > len(genManusia) {
			genManusia = d.Sequence
		}
	}
	for _, d := range simpanse {
		if len(d.Sequence) > len(genSimpanse) {
			genSimpanse = d.Sequence
		}
	}
	http.HandleFunc("/api/lcs", handler)
	http.Handle("/", http.FileServer(http.Dir("web")))
	http.FileServer(http.Dir("web"))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
