package main

func knapsackMemo(W int, weights, values []int, n int, memo [][]int) int {
	if n == 0 || W == 0 {
		return 0
	}
	if memo[n][W] != -1 {
		return memo[n][W] // <-- ini memoization (cache hit)
	}

	if weights[n-1] > W {
		memo[n][W] = knapsackMemo(W, weights, values, n-1, memo)
	} else {
		ambil := values[n-1] + knapsackMemo(W-weights[n-1], weights, values, n-1, memo)
		tidakAmbil := knapsackMemo(W, weights, values, n-1, memo)
		memo[n][W] = maxInt(ambil, tidakAmbil)
	}
	return memo[n][W]
}