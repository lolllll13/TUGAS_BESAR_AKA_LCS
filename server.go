package main

import (
    "fmt"
    "log"
    "net/http"
	"strconv"
)

func handler(w http.ResponseWriter, r *http.Request) {
	teks := r.URL.Query().Get("n")
	n, err := strconv.Atoi(teks)
	if (err != nil || n < 1 || n > 10000){
		http.Error(w, "n harus angka antara 1 hingga 10000", http.StatusBadRequest)
		return
	}
	fmt.Fprintln(w, "n =", n)
}

func runServer() {
	fmt.Println("server jalan di: http://localhost:8080 ")
    http.HandleFunc("/api/lcs", handler)
    log.Fatal(http.ListenAndServe(":8080", nil))
}