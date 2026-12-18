package main

func knapsackRekursif(W int, weights, values []int, n int, memo [][]int) int {
	if n == 0 || W == 0 {
		return 0
	}
	if n > len(weights) {
		n = len(weights)
	}
	if n > len(values) {
		n = len(values)
	}
	if memo[n][W] != -1 {
		return memo[n][W]
	}

	if weights[n-1] > W {
		memo[n][W] = knapsackRekursif(W, weights, values, n-1, memo)
	} else {
		ambil := values[n-1] + knapsackRekursif(W-weights[n-1], weights, values, n-1, memo)
		tidakAmbil := knapsackRekursif(W, weights, values, n-1, memo)
		memo[n][W] = maxInt(ambil, tidakAmbil)
	}

	return memo[n][W]
}