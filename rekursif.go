package main

func knapsackRekursif(W int, weights, values []int, n int, cek func(int)) int {
	if n <= 0 || W <= 0 {
		return 0
	}
	if n > len(weights) {
		n = len(weights)
	}
	dp := make([]int, W+1)
	prosesItem(dp, weights, values, n, cek)
	return dp[W]
}

func prosesItem(dp, weights, values []int, i int, cek func(int)) {
	if i == 0 {
		if cek != nil {
			cek(0)
		}
		return
	}
	prosesItem(dp, weights, values, i-1, cek)
	isiKapasitas(dp, weights[i-1], values[i-1], len(dp)-1)
	if cek != nil {
		cek(i)
	}
}

func isiKapasitas(dp []int, berat, nilai, w int) {
	if w == 0 {
		return
	}
	if w&4095 == 0 && ctx.Err() != nil {
		return false
	}
	if berat <= w { // operasi dasar: perbandingan
		dp[w] = maxInt(dp[w], nilai+dp[w-berat])
	}
	isiKapasitas(dp, berat, nilai, w-1)
}
