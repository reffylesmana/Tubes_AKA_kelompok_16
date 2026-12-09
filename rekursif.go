package main

import "context"

// ALGORITMA KNAPSACK REKURSIF MURNI
// Brute Force
// Kompleksitas waktu: O(2^n)
// Kompleksitas ruang: O(n)

func knapsackRekursif(
	ctx context.Context,
	W int,
	weights, values []int,
	n int,
	calls *uint64,
) (int, bool) {

	*calls++

	// Memeriksa timeout setiap 65536 pemanggilan.
	if (*calls & 65535) == 0 {
		if ctx.Err() != nil {
			return 0, false
		}
	}

	if n == 0 || W == 0 {
		return 0, true
	}

	if weights[n-1] > W {
		return knapsackRekursif(
			ctx, W, weights, values, n-1, calls,
		)
	}

	// Cabang mengambil item.
	ambilVal, ok1 := knapsackRekursif(
		ctx,
		W-weights[n-1],
		weights,
		values,
		n-1,
		calls,
	)

	if !ok1 {
		return 0, false
	}

	ambil := values[n-1] + ambilVal

	// Cabang tidak mengambil item.
	lewati, ok2 := knapsackRekursif(
		ctx,
		W,
		weights,
		values,
		n-1,
		calls,
	)

	if !ok2 {
		return 0, false
	}

	return maxInt(ambil, lewati), true
}
