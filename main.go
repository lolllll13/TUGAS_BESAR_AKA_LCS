package main

import (
	"fmt"
	"os"
	"time"
)

func main() {

		if len(os.Args) > 1 && os.Args[1] == "server" {
		JalankanServer()
		return
	}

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

	fmt.Println("\n=== PAIRING DATASET ===")
	pairs := PairByClass(humanGroups, chimpGroups)
	fmt.Println("Total pasangan:", len(pairs))

	for i := 0; i < 5; i++ {
		fmt.Println("Class:", pairs[i].Class)
		fmt.Println("Index:", pairs[i].Index)
		fmt.Println("Panjang Human:", len(pairs[i].HumanSequence))
		fmt.Println("Panjang Chimpanzee:", len(pairs[i].ChimpSequence))
		fmt.Println("--------------------")
	}

	fmt.Println("\n=== PENGUJIAN LCS DATASET DNA ===")

	pasangan := pairs[300]

	fmt.Println("Class:", pasangan.Class)
	fmt.Println("Index:", pasangan.Index)
	fmt.Println("Panjang DNA Human:", len(pasangan.HumanSequence))
	fmt.Println("Panjang DNA Chimpanzee:", len(pasangan.ChimpSequence))

	// LCS Iterative
	start := time.Now()
	panjangIterative, sequenceIterative := LCSIterative(
		pasangan.HumanSequence,
		pasangan.ChimpSequence,
	)
	waktuIterative := time.Since(start)

	// LCS Recursive
	start = time.Now()
	panjangRecursive, sequenceRecursive := LCSRecursive(
		pasangan.HumanSequence,
		pasangan.ChimpSequence,
	)
	waktuRecursive := time.Since(start)

	fmt.Println("\n--- HASIL ITERATIVE ---")
	fmt.Println("Panjang LCS:", panjangIterative)
	fmt.Println("Waktu:", waktuIterative)

	fmt.Println("\n--- HASIL RECURSIVE ---")
	fmt.Println("Panjang LCS:", panjangRecursive)
	fmt.Println("Waktu:", waktuRecursive)

	fmt.Println("\nHasil LCS sama:", panjangIterative == panjangRecursive)
	fmt.Println("Sequence LCS sama:", sequenceIterative == sequenceRecursive)

	file, err := os.Create("hasil_benchmark.csv")
	if err != nil {
		fmt.Println("Gagal membuat file:", err)
		return
	}

	defer file.Close()
	fmt.Fprintln(file, "Ukuran,Iterative_ns,Recursive_ns,LCS_Length")

	fmt.Println("\n=== BENCHMARK BERBAGAI UKURAN INPUT ===")
	ukuranInput := []int{10, 20, 50, 100, 200, 500}

	jumlahPengujian := 1000

	fmt.Printf("%-10s | %-18s | %-18s | %-12s\n", "Ukuran", "Iterative (ns)", "Recursive (ns)", "LCS Length")

	for _, ukuran := range ukuranInput {

		x := pasangan.HumanSequence[:ukuran]
		y := pasangan.ChimpSequence[:ukuran]

		// Benchmark Iterative
		start := time.Now()

		hasilIterative := 0

		for i := 0; i < jumlahPengujian; i++ {
			hasilIterative, _ = LCSIterative(x, y)
		}

		waktuIterative := time.Since(start).Nanoseconds()
		rataIterative := float64(waktuIterative) / float64(jumlahPengujian)

		// Benchmark Recursive
		start = time.Now()

		hasilRecursive := 0

		for i := 0; i < jumlahPengujian; i++ {
			hasilRecursive, _ = LCSRecursive(x, y)
		}

		waktuRecursive := time.Since(start).Nanoseconds()
		rataRecursive := float64(waktuRecursive) / float64(jumlahPengujian)
		if hasilIterative != hasilRecursive {
			fmt.Println("Hasil LCS berbeda!")
		}

		fmt.Printf("%-10d | %-18.2f | %-18.2f | %-12d\n", ukuran, rataIterative, rataRecursive, hasilIterative)

		fmt.Fprintf(file, "%d,%.2f,%.2f,%d\n", ukuran, rataIterative, rataRecursive, hasilIterative)
	}

}

