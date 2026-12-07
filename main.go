package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	weightsAll []int
	valuesAll  []int
)

type InfoResponse struct {
	TotalRows int    `json:"totalRows"`
	Filename  string `json:"filename"`
}

type RunRequest struct {
	N      int     `json:"n"`
	W      int     `json:"W"`
	UseIt  bool    `json:"useIt"`
	UseRec bool    `json:"useRec"`
	MaxRec int     `json:"maxRec"`
	Tmo    float64 `json:"tmo"`
}

type RunResponse struct {
	N             int      `json:"n"`
	W             int      `json:"W"`
	ItMs          *float64 `json:"itMs"`
	RecMs         *float64 `json:"recMs"`
	RecNote       string   `json:"recNote"`
	RecCalls      uint64   `json:"recCalls"`
	VIt           *int     `json:"vIt"`
	VRec          *int     `json:"vRec"`
	SelectedCount int      `json:"selectedCount"`
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// 1. MEMBACA DATASET CSV
func loadDataset(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	bufReader := bufio.NewReader(file)
	peek, err := bufReader.Peek(1024)
	if err != nil && len(peek) == 0 {
		return err
	}

	reader := csv.NewReader(bufReader)
	if strings.Contains(string(peek), ";") {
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
		clean := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(colName, "\ufeff")))
		if clean == "weight" {
			weightCol = idx
		} else if clean == "value" {
			valueCol = idx
		}
	}
	if weightCol == -1 || valueCol == -1 {
		return fmt.Errorf("kolom 'weight' atau 'value' tidak ditemukan di header CSV")
	}

	weightsAll = weightsAll[:0]
	valuesAll = valuesAll[:0]
	for i := 1; i < len(records); i++ {
		row := records[i]
		if weightCol >= len(row) || valueCol >= len(row) {
			continue
		}
		w, err1 := strconv.Atoi(strings.TrimSpace(row[weightCol]))
		v, err2 := strconv.Atoi(strings.TrimSpace(row[valueCol]))
		if err1 != nil || err2 != nil {
			continue
		}
		weightsAll = append(weightsAll, w)
		valuesAll = append(valuesAll, v)
	}
	if len(weightsAll) == 0 {
		return fmt.Errorf("tidak ada baris data valid di CSV")
	}
	return nil
}

// 2. KNAPSACK ITERATIF (DP Tabulation) - Theta(n*W)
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

// 3. KNAPSACK REKURSIF MURNI (dengan timeout) - O(2^n)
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
	lewati, ok2 := knapsackRekursif(ctx, W, weights, values, n-1, calls)
	if !ok2 {
		return 0, false
	}
	return maxInt(values[n-1]+ambilVal, lewati), true
}

func runBenchmark(req RunRequest) RunResponse {
	wSub := weightsAll[:req.N]
	vSub := valuesAll[:req.N]
	res := RunResponse{N: req.N, W: req.W}

	if req.UseIt {
		t0 := time.Now()
		hasilIt, terpilih := knapsackIteratif(req.W, wSub, vSub)
		ms := float64(time.Since(t0).Nanoseconds()) / 1e6
		if ms < 15.0 {
			const reps = 100
			tStart := time.Now()
			for rep := 0; rep < reps; rep++ {
				hasilIt, terpilih = knapsackIteratif(req.W, wSub, vSub)
			}
			ms = float64(time.Since(tStart).Nanoseconds()) / float64(reps) / 1e6
		}
		res.ItMs = &ms
		res.VIt = &hasilIt
		res.SelectedCount = len(terpilih)
	}

	if req.UseRec {
		if req.N > req.MaxRec {
			res.RecNote = fmt.Sprintf("dilewati (n > %d)", req.MaxRec)
			return res
		}
		timeoutDur := time.Duration(req.Tmo * float64(time.Second))
		if timeoutDur <= 0 {
			timeoutDur = 5 * time.Second
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeoutDur)
		defer cancel()

		var calls uint64
		t0 := time.Now()
		hasilRek, ok := knapsackRekursif(ctx, req.W, wSub, vSub, req.N, &calls)
		durasi := time.Since(t0)
		res.RecCalls = calls

		if !ok {
			res.RecNote = fmt.Sprintf("timeout (> %.1f s)", req.Tmo)
			return res
		}
		ms := float64(durasi.Nanoseconds()) / 1e6
		if ms < 5.0 {
			const reps = 50
			tStart := time.Now()
			allOk := true
			for rep := 0; rep < reps; rep++ {
				var c uint64
				if _, okRep := knapsackRekursif(ctx, req.W, wSub, vSub, req.N, &c); !okRep {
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
	return res
}

func handleInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(InfoResponse{
		TotalRows: len(weightsAll),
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

	if req.N > len(weightsAll) {
		req.N = len(weightsAll)
	}
	if req.N < 1 {
		req.N = 1
	}
	if req.W < 1 {
		req.W = 500
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(runBenchmark(req))
}

func main() {
	if err := loadDataset("data_knapsack.csv"); err != nil {
		fmt.Println("Gagal memuat data_knapsack.csv:", err)
		return
	}

	fmt.Printf("Berhasil memuat %d data pengajuan kredit dari data_knapsack.csv\n", len(weightsAll))
	fmt.Println("Buka browser dan akses: http://localhost:8080")
	fmt.Println("Tekan Ctrl+C di terminal untuk menghentikan server.")

	http.Handle("/", http.FileServer(http.Dir(".")))
	http.HandleFunc("/api/info", handleInfo)
	http.HandleFunc("/api/run", handleRun)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}