package main

func LCSRecursiveHelper(x string, y string, i int, j int, memo [][]int) int {

    // Kondisi dasar
    if i == 0 || j == 0 {
        return 0
    }

    // Mengecek apakah hasil sudah pernah dihitung
    if memo[i][j] != -1 {
        return memo[i][j]
    }

    // Jika karakter sama
    if x[i-1] == y[j-1] {
        memo[i][j] = 1 + LCSRecursiveHelper(x, y, i-1, j-1, memo)
    } else {
		        // Jika karakter berbeda
        memo[i][j] = LCSRecursiveHelper(x, y, i-1, j, memo)

        kiri := LCSRecursiveHelper(x, y, i, j-1, memo)

        if kiri > memo[i][j] {
            memo[i][j] = kiri
        }
    }

    return memo[i][j]
}

func LCSRecursive(x string, y string) (int, string) {

    m := len(x)
    n := len(y)

    // Membuat tabel memo
    memo := make([][]int, m+1)

    for i := 0; i <= m; i++ {
        memo[i] = make([]int, n+1)

        for j := 0; j <= n; j++ {
            memo[i][j] = -1
        }
    }

    // Menghitung panjang LCS
    panjang := LCSRecursiveHelper(x, y, m, n, memo)

    // Membangun sequence LCS
    i := m
    j := n
    lcs := ""

    for i > 0 && j > 0 {
        if x[i-1] == y[j-1] {
            lcs = string(x[i-1]) + lcs
            i--
            j--
        } else if memo[i-1][j] > memo[i][j-1] {
            i--
        } else {
            j--
        }
    }

    return panjang, lcs
}