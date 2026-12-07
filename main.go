package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Item struct {
	Weight int
	Value  int
}

var (
	weightsAvg   []int
	valuesAvg    []int
	weightsBest  []int
	valuesBest   []int
	weightsWorst []int
	valuesWorst  []int
)

type InfoResponse struct {
	TotalRows int    `json:"totalRows"`
	Filename  string `json:"filename"`
}

type RunRequest struct {
	N      int     `json:"n"`
	W      int     `json:"W"`
	Case   string  `json:"case"` // "all", "best", "average", "worst"
	UseIt  bool    `json:"useIt"`
	UseRec bool    `json:"useRec"`
	MaxRec int     `json:"maxRec"`
	Tmo    float64 `json:"tmo"`
}

type CaseResult struct {
	ItMs          *float64 `json:"itMs"`
	RecMs         *float64 `json:"recMs"`
	RecNote       string   `json:"recNote"`
	RecCalls      uint64   `json:"recCalls"`
	VIt           *int     `json:"vIt"`
	VRec          *int     `json:"vRec"`
	SelectedCount int      `json:"selectedCount"`
}

type RunResponse struct {
	N       int         `json:"n"`
	W       int         `json:"W"`
	Best    *CaseResult `json:"best,omitempty"`
	Average *CaseResult `json:"average,omitempty"`
	Worst   *CaseResult `json:"worst,omitempty"`
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// 1. MEMBACA DATASET CSV & MENYIAPKAN DATA BEST, AVERAGE, WORST
func loadDataset(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	bufReader := bufio.NewReader(file)
	firstLine, err := bufReader.Peek(1024)
	if err != nil && len(firstLine) == 0 {
		return err
	}

	reader := csv.NewReader(bufReader)
	if strings.Contains(string(firstLine), ";") {
		reader.Comma = ';'
	} else {
		reader.Comma = ','
	}

	records, err := reader.ReadAll()
	if err != nil {
		return err
	}
	if len(records) < 2 {
		return fmt.Errorf("file CSV kosong atau tidak memiliki data")
	}

	weightCol, valueCol := -1, -1
	for idx, colName := range records[0] {
		cleanName := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(colName, "\ufeff")))
		if cleanName == "weight" {
			weightCol = idx
		} else if cleanName == "value" {
			valueCol = idx
		}
	}

	if weightCol == -1 || valueCol == -1 {
		return fmt.Errorf("kolom 'weight' atau 'value' tidak ditemukan di header CSV")
	}

	var items []Item
	for i := 1; i < len(records); i++ {
		wStr := strings.TrimSpace(records[i][weightCol])
		vStr := strings.TrimSpace(records[i][valueCol])

		w, err1 := strconv.Atoi(wStr)
		v, err2 := strconv.Atoi(vStr)
		if err1 != nil || err2 != nil {
			continue
		}
		items = append(items, Item{Weight: w, Value: v})
	}

	n := len(items)
	weightsAvg = make([]int, n)
	valuesAvg = make([]int, n)
	for i, it := range items {
		weightsAvg[i] = it.Weight
		valuesAvg[i] = it.Value
	}

	// Best Case: urutkan weight dari terbesar ke terkecil (banyak item > W -> pruning maksimal)
	bestItems := make([]Item, n)
	copy(bestItems, items)
	sort.Slice(bestItems, func(i, j int) bool {
		if bestItems[i].Weight == bestItems[j].Weight {
			return bestItems[i].Value < bestItems[j].Value
		}
		return bestItems[i].Weight > bestItems[j].Weight
	})
	weightsBest = make([]int, n)
	valuesBest = make([]int, n)
	for i, it := range bestItems {
		weightsBest[i] = it.Weight
		valuesBest[i] = it.Value
	}

	// Worst Case: urutkan weight dari terkecil ke terbesar (semua item muat -> percabangan penuh 2^n)
	worstItems := make([]Item, n)
	copy(worstItems, items)
	sort.Slice(worstItems, func(i, j int) bool {
		if worstItems[i].Weight == worstItems[j].Weight {
			return worstItems[i].Value > worstItems[j].Value
		}
		return worstItems[i].Weight < worstItems[j].Weight
	})
	weightsWorst = make([]int, n)
	valuesWorst = make([]int, n)
	for i, it := range worstItems {
		weightsWorst[i] = it.Weight
		valuesWorst[i] = it.Value
	}

	return nil
}

// =========================================================================
// ALGORITMA 1: DP ITERATIF LENGKAP (Bottom-Up Tabulation + Backtracking)
// Kompleksitas Waktu: Theta(n * W) | Kompleksitas Ruang: O(n * W)
// =========================================================================
func knapsackIteratif(W int, weights, values []int) (int, []int) {
	n := len(weights)

	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, W+1)
	}

	for i := 1; i <= n; i++ {
		wt := weights[i-1]
		val := values[i-1]

		for w := 1; w <= W; w++ {
			if wt <= w {
				dp[i][w] = maxInt(dp[i-1][w], val+dp[i-1][w-wt])
			} else {
				dp[i][w] = dp[i-1][w]
			}
		}
	}

	// Melacak nasabah yang terpilih (Backtracking)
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

// =========================================================================
// ALGORITMA 4: REKURSI MURNI STANDAR (Top-Down Brute-Force Tree)
// Kompleksitas Waktu: Best Omega(n) | Average & Worst O(2^n) | Ruang: O(n)
// =========================================================================
func knapsackRekursif(ctx context.Context, W int, weights, values []int, n int, calls *uint64) (int, bool) {
	*calls++
	if (*calls & 65535) == 0 {
		if ctx.Err() != nil {
			return 0, false
		}
	}

	if n == 0 || W == 0 {
		return 0, true
	}

	if weights[n-1] > W {
		return knapsackRekursif(ctx, W, weights, values, n-1, calls)
	}

	ambilVal, ok1 := knapsackRekursif(ctx, W-weights[n-1], weights, values, n-1, calls)
	if !ok1 {
		return 0, false
	}
	ambil := values[n-1] + ambilVal

	lewati, ok2 := knapsackRekursif(ctx, W, weights, values, n-1, calls)
	if !ok2 {
		return 0, false
	}

	return maxInt(ambil, lewati), true
}

func runSingleCase(caseType string, n, W int, useIt, useRec bool, maxRec int, tmo float64) *CaseResult {
	var wSub, vSub []int
	switch caseType {
	case "best":
		wSub = weightsBest[:n]
		vSub = valuesBest[:n]
	case "worst":
		wSub = weightsWorst[:n]
		vSub = valuesWorst[:n]
	default:
		wSub = weightsAvg[:n]
		vSub = valuesAvg[:n]
	}

	res := &CaseResult{}

	// 1. Pengukuran Algoritma 1 (DP Iteratif Lengkap)
	if useIt {
		t0 := time.Now()
		hasilIt, terpilih := knapsackIteratif(W, wSub, vSub)
		durasi := time.Since(t0)

		ms := float64(durasi.Nanoseconds()) / 1e6
		if ms < 15.0 {
			reps := 100
			tStart := time.Now()
			for rep := 0; rep < reps; rep++ {
				hasilIt, terpilih = knapsackIteratif(W, wSub, vSub)
			}
			ms = float64(time.Since(tStart).Nanoseconds()) / float64(reps) / 1e6
		}

		res.ItMs = &ms
		res.VIt = &hasilIt
		res.SelectedCount = len(terpilih)
	}

	// 2. Pengukuran Algoritma 4 (Rekursi Murni Standar)
	if useRec {
		if n > maxRec {
			res.RecNote = fmt.Sprintf("dilewati (n > %d)", maxRec)
		} else {
			timeoutDur := time.Duration(tmo * float64(time.Second))
			if timeoutDur <= 0 {
				timeoutDur = 5 * time.Second
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeoutDur)

			var calls uint64
			t0 := time.Now()
			hasilRek, ok := knapsackRekursif(ctx, W, wSub, vSub, n, &calls)
			durasi := time.Since(t0)
			res.RecCalls = calls

			if !ok {
				res.RecNote = fmt.Sprintf("timeout (> %.1f s)", tmo)
			} else {
				ms := float64(durasi.Nanoseconds()) / 1e6
				if ms < 5.0 {
					reps := 50
					tStart := time.Now()
					allOk := true
					for rep := 0; rep < reps; rep++ {
						var c uint64
						if _, okRep := knapsackRekursif(ctx, W, wSub, vSub, n, &c); !okRep {
							allOk = false
							break
						}
					}
					if allOk {
						ms = float64(time.Since(tStart).Nanoseconds()) / float64(reps) / 1e6
					}
				}
				res.RecMs = &ms
				res.VRec = &hasilRek
			}
			cancel()
		}
	}

	return res
}

func handleInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(InfoResponse{
		TotalRows: len(weightsAvg),
		Filename:  "data_knapsack.csv",
	})
}

func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.N > len(weightsAvg) {
		req.N = len(weightsAvg)
	}
	if req.N < 1 {
		req.N = 1
	}
	if req.W < 1 {
		req.W = 500
	}
	if req.Case == "" {
		req.Case = "all"
	}

	resp := RunResponse{N: req.N, W: req.W}

	switch req.Case {
	case "best":
		resp.Best = runSingleCase("best", req.N, req.W, req.UseIt, req.UseRec, req.MaxRec, req.Tmo)
	case "average":
		resp.Average = runSingleCase("average", req.N, req.W, req.UseIt, req.UseRec, req.MaxRec, req.Tmo)
	case "worst":
		resp.Worst = runSingleCase("worst", req.N, req.W, req.UseIt, req.UseRec, req.MaxRec, req.Tmo)
	default:
		resp.Best = runSingleCase("best", req.N, req.W, req.UseIt, req.UseRec, req.MaxRec, req.Tmo)
		resp.Average = runSingleCase("average", req.N, req.W, req.UseIt, req.UseRec, req.MaxRec, req.Tmo)
		resp.Worst = runSingleCase("worst", req.N, req.W, req.UseIt, req.UseRec, req.MaxRec, req.Tmo)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	if err := loadDataset("data_knapsack.csv"); err != nil {
		fmt.Println("Gagal memuat data_knapsack.csv:", err)
		return
	}

	fmt.Printf("Berhasil memuat %d data pengajuan kredit dari data_knapsack.csv (Best, Average, Worst siap)\n", len(weightsAvg))
	fmt.Println("Buka browser dan akses: http://localhost:8080")
	fmt.Println("Tekan Ctrl+C di terminal untuk menghentikan server.")

	http.Handle("/", http.FileServer(http.Dir(".")))
	http.HandleFunc("/api/info", handleInfo)
	http.HandleFunc("/api/run", handleRun)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}