package main

// ALGORITMA KNAPSACK ITERATIF
// Kompleksitas waktu: Theta(n * W)
// Kompleksitas ruang: O(n * W)

func knapsackIteratif(W int, weights, values []int) (int, []int) {
	n := len(weights)

	dp := make([][]int, n+1)

	for i := range dp {
		dp[i] = make([]int, W+1)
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