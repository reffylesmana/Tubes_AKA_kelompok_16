package main

func knapsackRekursif(W int, weights, values []int, n int, cek func(int)) int {
	if n <= 0 || W <= 0 {
		return 0
	}
	if n > len(weights) {
		n = len(weights)
	}

	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, W+1)
	}

	// isiKolom: rekursi dimensi w (pengganti loop dalam "for w := 1; w <= W; w++")
	var isiKolom func(i, w int)
	isiKolom = func(i, w int) {
		if w == 0 {
			return // basis: dp[i][0] = 0 (default dari make)
		}
		isiKolom(i, w-1) // isi kolom w-1 dulu

		if weights[i-1] > w { // ifelse: berat item > sisa kapasitas
			dp[i][w] = dp[i-1][w]
		} else {
			ambil := values[i-1] + dp[i-1][w-weights[i-1]]
			tidakAmbil := dp[i-1][w]
			if ambil > tidakAmbil { // operasi dasar: perbandingan (ganti maxInt)
				dp[i][w] = ambil
			} else {
				dp[i][w] = tidakAmbil
			}
		}
	}

	// isiBaris: rekursi dimensi i (pengganti loop luar "for i := 1; i <= n; i++")
	var isiBaris func(i int)
	isiBaris = func(i int) {
		if i == 0 { // basis: dp[0][w] = 0
			if cek != nil {
				cek(0)
			}
			return
		}
		isiBaris(i - 1) // isi baris i-1 dulu
		isiKolom(i, W)  // baru isi kolom w = 1..W untuk baris ke-i
		if cek != nil {
			cek(i)
		}
	}

	isiBaris(n)
	return dp[n][W]
}