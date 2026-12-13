package main

func LCSRecursiveHelper(x string, y string, i int, j int, memo [][]int32) int32 {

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
    // int32 (4 byte) memakai setengah memori dibanding int (8 byte).
    memo := make([][]int32, m+1)

    for i := 0; i <= m; i++ {
        memo[i] = make([]int32, n+1)

        for j := 0; j <= n; j++ {
            memo[i][j] = -1
        }
    }

    // Menghitung panjang LCS
    panjang := int(LCSRecursiveHelper(x, y, m, n, memo))

    // Membangun sequence LCS
    // Huruf dikumpulkan dari belakang ke depan, lalu dibalik di akhir.
    i := m
    j := n
    lcs := make([]byte, 0, panjang)

    for i > 0 && j > 0 {
        if x[i-1] == y[j-1] {
            lcs = append(lcs, x[i-1])
            i--
            j--
        } else if memo[i-1][j] > memo[i][j-1] {
            i--
        } else {
            j--
        }
    }

    balikUrutan(lcs)

    return panjang, string(lcs)
}