package main

import (
	"fmt"
	"os"
	"time"
)

func main() {

	human, err := LoadDataset("dataset/human.txt")
	if err != nil {
		fmt.Println("Gagal membaca dataset human:", err)
		return
	}

	chimpanzee, err := LoadDataset("dataset/chimpanzee.txt")
	if err != nil {
		fmt.Println("Gagal membaca dataset chimpanzee:", err)
		return
	}

	fmt.Println("=== HASIL PEMBACAAN DATASET ===")
	fmt.Println("Jumlah data manusia:", len(human))
	fmt.Println("Jumlah data simpanse:", len(chimpanzee))

	fmt.Println("\n=== CONTOH DATA HUMAN ===")
	fmt.Println("Sequence:", human[0].Sequence[:20])
	fmt.Println("Class:", human[0].Class)

	fmt.Println("\n=== CONTOH DATA CHIMPANZEE ===")
	fmt.Println("Sequence:", chimpanzee[0].Sequence[:20])
	fmt.Println("Class:", chimpanzee[0].Class)

	humanGroups := GroupByClass(human)
	chimpGroups := GroupByClass(chimpanzee)

	fmt.Println("\n=== JUMLAH DATA BERDASARKAN CLASS ===")

	for class := 0; class <= 6; class++ {
		fmt.Printf("Class %d | Human: %d | Chimpanzee: %d\n", class, len(humanGroups[class]), len(chimpGroups[class]))
	}

	panjangRecursive, sequenceRecursive := LCSRecursive("ABCDE", "ACE")

	fmt.Println("\n=== TEST LCS RECURSIVE ===")
	fmt.Println("Panjang LCS:", panjangRecursive)
	fmt.Println("Sequence LCS:", sequenceRecursive)
	fmt.Println("\n=== PERBANDINGAN ALGORITMA ===")

	x := "ABCDE"
	y := "ACE"

	panjang1, sequence1 := LCSIterative(x, y)
	panjang2, sequence2 := LCSRecursive(x, y)

	fmt.Println("Input X:", x)
	fmt.Println("Input Y:", y)

	fmt.Println("\nIterative:")
	fmt.Println("Panjang:", panjang1)
	fmt.Println("Sequence:", sequence1)

	fmt.Println("\nRecursive:")
	fmt.Println("Panjang:", panjang2)
	fmt.Println("Sequence:", sequence2)

	file, err := os.Create("hasil_benchmark.csv")

	if err != nil {
		fmt.Println("Gagal membuat file:", err)
		return
	}

	defer file.Close()
	fmt.Fprintln(file, "Ukuran,Iterative,Recursive")

	fmt.Println("\n=== BENCHMARK BERBAGAI UKURAN INPUT ===")

	ukuranInput := []int{10, 20, 50, 100, 200, 500, 1000}

	jumlahPengujian := 1000

	fmt.Println("Ukuran | Iterative (ns) | Recursive (ns)")

	for _, ukuran := range ukuranInput {

		// Membuat dua DNA untuk pengujian
		x := ""
		y := ""

		for i := 0; i < ukuran; i++ {
			x += "A"
			y += "T"
		}

		// Benchmark Iterative
		start := time.Now()

		hasilIterative := 0

		for i := 0; i < jumlahPengujian; i++ {
			hasilIterative, _ = LCSIterative(x, y)
		}

		waktuIterative := time.Since(start).Nanoseconds()
		rataIterative := waktuIterative / int64(jumlahPengujian)

		// Benchmark Recursive
		start = time.Now()

		hasilRecursive := 0

		for i := 0; i < jumlahPengujian; i++ {
			hasilRecursive, _ = LCSRecursive(x, y)
		}

		waktuRecursive := time.Since(start).Nanoseconds()
		rataRecursive := waktuRecursive / int64(jumlahPengujian)
		if hasilIterative != hasilRecursive {
			fmt.Println("Hasil LCS berbeda!")
		}
		fmt.Printf("%d | %d | %d\n", ukuran, rataIterative, rataRecursive)
		fmt.Fprintf(file, "%d,%d,%d\n", ukuran, rataIterative, rataRecursive)
	}

}
func BuatDNA(panjang int) string {
	huruf := "ATGC"
	dna := ""

	for i := 0; i < panjang; i++ {
		dna += string(huruf[i%4])
	}

	return dna
}
