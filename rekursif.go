package main

import "context"
func knapsackRekursif(ctx context.Context, W int, weights, values []int, n int, calls *uint64, cek func(int)) (int, bool) {
	if n <= 0 || W <= 0 {
		*calls++
		return 0, true
	}
	if n > len(weights) {
		n = len(weights)
	}
	dp := make([]int, W+1)
	if !prosesItem(ctx, dp, weights, values, n, calls, cek) {
		return 0, false
	}
	return dp[W], true
}
func prosesItem(ctx context.Context, dp, weights, values []int, i int, calls *uint64, cek func(int)) bool {
	if !hitungPanggilan(ctx, calls) {
		return false
	}
	if i == 0 {
		if cek != nil {
			cek(0)
		}
		return true
	}
	if !prosesItem(ctx, dp, weights, values, i-1, calls, cek) {
		return false
	}
	if !isiKapasitas(ctx, dp, weights[i-1], values[i-1], len(dp)-1, calls) {
		return false
	}
	if cek != nil {
		cek(i)
	}
	return true
}
func isiKapasitas(ctx context.Context, dp []int, berat, nilai, w int, calls *uint64) bool {
	if !hitungPanggilan(ctx, calls) {
		return false
	}
	if w == 0 {
		return true
	}
	if berat <= w { // operasi dasar: perbandingan
		dp[w] = maxInt(dp[w], nilai+dp[w-berat])
	}
	return isiKapasitas(ctx, dp, berat, nilai, w-1, calls)
}
func hitungPanggilan(ctx context.Context, calls *uint64) bool {
	*calls++
	return *calls&65535 != 0 || ctx.Err() == nil
}