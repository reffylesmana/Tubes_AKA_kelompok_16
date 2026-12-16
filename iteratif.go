package main

// ALGORITMA KNAPSACK ITERATIF
// Kompleksitas waktu: Theta(n * W)
// Kompleksitas ruang: O(n * W)
//
// cek adalah pengait (hook) untuk pengukuran waktu. cek(0) dipanggil sekali
// sebelum pengisian tabel, dan cek(i) dipanggil setelah baris ke-i selesai.
// Pemanggilannya O(1) per item, sehingga orde Theta(n * W) tidak berubah.
// Isi nil bila tidak diperlukan.
func knapsackIteratif(W int, weights, values []int, cek func(int)) (int, []int) {
	n := len(weights)

	dp := make([][]int, n+1)

	for i := range dp {
		dp[i] = make([]int, W+1)
	}

	if cek != nil {
		cek(0)
	}

	for i := 1; i <= n; i++ {
		wt := weights[i-1]
		val := values[i-1]

		for w := 1; w <= W; w++ {
			if wt <= w {
				dp[i][w] = maxInt(
					dp[i-1][w],
					val+dp[i-1][w-wt],
				)
			} else {
				dp[i][w] = dp[i-1][w]
			}
		}

		if cek != nil {
			cek(i)
		}
	}

	// Backtracking untuk mencari item terpilih.
	var terpilih []int
	sisaW := W

	for i := n; i > 0; i-- {
		if dp[i][sisaW] != dp[i-1][sisaW] {
			terpilih = append(terpilih, i)
			sisaW -= weights[i-1]
		}
	}

	// Membalik urutan agar indeks nasabah terpilih terurut menaik (1..n).
	for l, r := 0, len(terpilih)-1; l < r; l, r = l+1, r-1 {
		terpilih[l], terpilih[r] = terpilih[r], terpilih[l]
	}

	return dp[n][W], terpilih
}