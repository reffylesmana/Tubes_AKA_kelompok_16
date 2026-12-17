package main

import "context"

func knapsackRekursif(ctx context.Context, W int, weights, values []int, n int, cek func(int)) (int, bool) {
	if n <= 0 || W <= 0 {
		return 0, true
	}
	if n > len(weights) {
		n = len(weights)
	}
	dp := make([]int, W+1)
	if !prosesItem(ctx, dp, weights, values, n, cek) {
		return 0, false
	}
	return dp[W], true
}

func prosesItem(ctx context.Context, dp, weights, values []int, i int, cek func(int)) bool {
	if ctx.Err() != nil {
		return false
	}
	if i == 0 {
		if cek != nil {
			cek(0)
		}
		return true
	}
	if !prosesItem(ctx, dp, weights, values, i-1, cek) {
		return false
	}
	if !isiKapasitas(ctx, dp, weights[i-1], values[i-1], len(dp)-1) {
		return false
	}
	if cek != nil {
		cek(i)
	}
	return true
}

func isiKapasitas(ctx context.Context, dp []int, berat, nilai, w int) bool {
	if w == 0 {
		return true
	}
	if w&4095 == 0 && ctx.Err() != nil {
		return false
	}
	if berat <= w { // operasi dasar: perbandingan
		dp[w] = maxInt(dp[w], nilai+dp[w-berat])
	}
	return isiKapasitas(ctx, dp, berat, nilai, w-1)
}
