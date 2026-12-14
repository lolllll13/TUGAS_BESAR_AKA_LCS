package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

var genManusia string
var genSimpanse string


func handler(w http.ResponseWriter, r *http.Request) {
	teks := r.URL.Query().Get("n")
	n, err := strconv.Atoi(teks)
	if err != nil || n < 1 || n > 10000 {
		http.Error(w, "n harus angka antara 1 hingga 10000", http.StatusBadRequest)
		return
	}
	x := genManusia[:n]
	y := genSimpanse[:n]
	ulangan := 0
	panjang := 0
	mulai := time.Now()
	for time.Since(mulai) < 100*time.Millisecond {
		panjang,_ = LCSIterative(x, y)
		ulangan++
	}
	waktu := time.Since(mulai).Nanoseconds() / int64(ulangan)
	fmt.Fprintln(w,"Panjang LCS:", panjang) 
	fmt.Fprintln(w,"Waktu:", waktu, "ns")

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
	log.Fatal(http.ListenAndServe(":8080", nil))
}
