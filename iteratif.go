package main

// ALGORITMA KNAPSACK ITERATIF (DP 2 Dimensi + Backtracking tanpa Reverse)
// Kompleksitas waktu : Theta(n * W)
// Kompleksitas ruang : O(n * W)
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

	// Backtracking untuk mencari nasabah terpilih (tanpa reverse, urutan n -> 1).
	var terpilih []int
	sisaW := W

	for i := n; i > 0; i-- {
		if dp[i][sisaW] != dp[i-1][sisaW] {
			terpilih = append(terpilih, i)
			sisaW -= weights[i-1]
		}
	}

	return dp[n][W], terpilih
}
