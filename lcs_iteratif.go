
package main

func LCSIterative(x string, y string) (int, string) {
    m := len(x)
    n := len(y)

    // Membuat tabel DP
    // int32 (4 byte) cukup untuk panjang LCS sampai 2 miliar, dan memakai
    // setengah memori dibanding int (8 byte): n = 10000 -> ±400 MB, bukan ±800 MB.
    dp := make([][]int32, m+1)

    for i := 0; i <= m; i++ {
        dp[i] = make([]int32, n+1)
    }

    // Mengisi tabel DP
    for i := 1; i <= m; i++ {
        for j := 1; j <= n; j++ {

            if x[i-1] == y[j-1] {
                dp[i][j] = dp[i-1][j-1] + 1
            } else if dp[i-1][j] > dp[i][j-1] {
                dp[i][j] = dp[i-1][j]
            } else {
                dp[i][j] = dp[i][j-1]
            }

        }
    }

    // Mengambil panjang LCS
    panjang := int(dp[m][n])

    // Membangun sequence LCS
    // Huruf dikumpulkan dari belakang ke depan, lalu dibalik di akhir.
    // (Cara lama "lcs = huruf + lcs" membuat string baru setiap kali,
    // sehingga makin lambat untuk LCS yang panjang.)
    i := m
    j := n
    lcs := make([]byte, 0, panjang)

    for i > 0 && j > 0 {
        if x[i-1] == y[j-1] {
            lcs = append(lcs, x[i-1])
            i--
            j--
        } else if dp[i-1][j] > dp[i][j-1] {
            i--
        } else {
            j--
        }
    }

    balikUrutan(lcs)

    return panjang, string(lcs)
}

// balikUrutan membalik isi slice byte (huruf pertama <-> terakhir, dst).
// Dipakai oleh LCSIterative dan LCSRecursive.
func balikUrutan(b []byte) {
    for kiri, kanan := 0, len(b)-1; kiri < kanan; kiri, kanan = kiri+1, kanan-1 {
        b[kiri], b[kanan] = b[kanan], b[kiri]
    }
}
