package main

func knapsackRekursif(W int, weights, values []int, n int, cek func(int)) int {
	if n <= 0 || W <= 0 {
		return 0
	}
	if n > len(weights) {
		n = len(weights)
	}
	if n > len(values) {
		n = len(values)
	}

	dp := make([]int, W+1)

	var isiItem func(i int)
	isiItem = func(i int) {
		if i > n {
			return
		}
		wt := weights[i-1]
		val := values[i-1]

		var isiKapasitas func(w int)
		isiKapasitas = func(w int) {
			if w < wt {
				return
			}
			if ambil := dp[w-wt] + val; ambil > dp[w] {
				dp[w] = ambil
			}
			isiKapasitas(w - 1)
		}

		isiKapasitas(W)
		if cek != nil {
			cek(i)
		}
		isiItem(i + 1)
	}

	isiItem(1)
	return dp[W]
}