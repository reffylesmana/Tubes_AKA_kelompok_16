package main

import "context"

// ALGORITMA KNAPSACK REKURSIF (DP 1 DIMENSI)
// Waktu: Theta(n * W)
// Ruang: O(W) untuk tabel dp, O(n + W) untuk stack rekursi
// Asumsi: semua berat tidak negatif.
//
// cek adalah pengait untuk pengukuran waktu: cek(0) dipanggil saat rekursi
// mencapai dasar, dan cek(i) dipanggil setelah item ke-i selesai diproses.
// Pemanggilannya O(1) per item, sehingga Theta(n * W) tidak berubah.
// Isi nil bila tidak diperlukan.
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

// prosesItem: setelah selesai, dp[w] = nilai terbaik dari item 1..i
// dengan kapasitas w.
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

// isiKapasitas memperbarui dp[w], dp[w-1], ..., dp[1] untuk satu item.
// Urutan menurun menjamin setiap item diambil paling banyak satu kali.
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

// hitungPanggilan menghitung pemanggilan dan memeriksa timeout
// setiap 65536 pemanggilan. Tidak memengaruhi kompleksitas.
func hitungPanggilan(ctx context.Context, calls *uint64) bool {
	*calls++
	return *calls&65535 != 0 || ctx.Err() == nil
}