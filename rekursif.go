package main

func knapsackRekursif(W int, weights, values []int, n int, dp []int, i int, w int, cek func(int)) int {
	if n <= 0 || W <= 0 {
		return 0
	}
	if n > len(weights) {
		n = len(weights)
	}
	if dp == nil {
		dp = make([]int, W+1)
		i = 1
		w = W
	}

	if i > n {
		return dp[W]
	} else if w == 0 {
		if cek != nil {
			cek(i)
		}
		return knapsackRekursif(W, weights, values, n, dp, i+1, W, cek)
	} else {
		if weights[i-1] <= w {
			dp[w] = maxInt(dp[w], values[i-1]+dp[w-weights[i-1]])
		}
		return knapsackRekursif(W, weights, values, n, dp, i, w-1, cek)
	}
}