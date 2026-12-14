
package main

func LCSIterative(x string, y string) (int, string) {
    m := len(x)
    n := len(y)

    // Membuat tabel DP
    dp := make([][]int, m+1)

    for i := 0; i <= m; i++ {
        dp[i] = make([]int, n+1)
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
    panjang := dp[m][n]

    // Membangun sequence LCS
    i := m
    j := n
    lcs := ""

    for i > 0 && j > 0 {
        if x[i-1] == y[j-1] {
            lcs = string(x[i-1]) + lcs
            i--
            j--
        } else if dp[i-1][j] > dp[i][j-1] {
            i--
        } else {
            j--
        }
    }

    return panjang, lcs
}
