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

type Item struct {
	Weight int
	Value  int
}

var (
	weights []int
	values  []int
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

// 1. MEMBACA DATASET CSV SESUAI URUTAN ASLI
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
		cleanName := strings.ToLower(
			strings.TrimSpace(strings.TrimPrefix(colName, "\ufeff")),
		)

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
		if weightCol >= len(records[i]) || valueCol >= len(records[i]) {
			continue
		}

		wStr := strings.TrimSpace(records[i][weightCol])
		vStr := strings.TrimSpace(records[i][valueCol])

		w, err1 := strconv.Atoi(wStr)
		v, err2 := strconv.Atoi(vStr)

		if err1 != nil || err2 != nil {
			continue
		}

		items = append(items, Item{
			Weight: w,
			Value:  v,
		})
	}

	// Menyimpan data sesuai urutan asli CSV.
	weights = make([]int, len(items))
	values = make([]int, len(items))

	for i, item := range items {
		weights[i] = item.Weight
		values[i] = item.Value
	}

	return nil
}

// 2. MENJALANKAN PENGUJIAN
// Menggunakan satu dataset dengan urutan asli.

func runSingleCase(
	n, W int,
	useIt, useRec bool,
	maxRec int,
	tmo float64,
) *CaseResult {

	wSub := weights[:n]
	vSub := values[:n]

	res := &CaseResult{}

	// PENGUJIAN ITERATIF
	if useIt {
		t0 := time.Now()

		hasilIt, terpilih := knapsackIteratif(
			W, wSub, vSub,
		)

		durasi := time.Since(t0)

		ms := float64(durasi.Nanoseconds()) / 1e6

		// Pengulangan untuk meningkatkan akurasi pengukuran.
		if ms < 15.0 {
			reps := 100

			tStart := time.Now()

			for rep := 0; rep < reps; rep++ {
				hasilIt, terpilih = knapsackIteratif(
					W, wSub, vSub,
				)
			}

			ms = float64(time.Since(tStart).Nanoseconds()) /
				float64(reps) / 1e6
		}

		res.ItMs = &ms
		res.VIt = &hasilIt
		res.SelectedCount = len(terpilih)
	}

	// PENGUJIAN REKURSIF
	if useRec {
		if n > maxRec {
			res.RecNote = fmt.Sprintf(
				"dilewati (n > %d)", maxRec,
			)
		} else {
			timeoutDur := time.Duration(
				tmo * float64(time.Second),
			)

			if timeoutDur <= 0 {
				timeoutDur = 5 * time.Second
			}

			ctx, cancel := context.WithTimeout(
				context.Background(),
				timeoutDur,
			)
			defer cancel()

			var calls uint64

			t0 := time.Now()

			hasilRek, ok := knapsackRekursif(
				ctx,
				W,
				wSub,
				vSub,
				n,
				&calls,
			)

			durasi := time.Since(t0)
			res.RecCalls = calls

			if !ok {
				res.RecNote = fmt.Sprintf(
					"timeout (> %.1f s)", tmo,
				)
			} else {
				ms := float64(durasi.Nanoseconds()) / 1e6

				// Pengulangan untuk pengukuran yang sangat singkat.
				if ms < 5.0 {
					reps := 50

					tStart := time.Now()
					allOk := true

					for rep := 0; rep < reps; rep++ {
						var c uint64

						if _, okRep := knapsackRekursif(
							ctx, W, wSub, vSub, n, &c,
						); !okRep {
							allOk = false
							break
						}
					}

					if allOk {
						ms = float64(
							time.Since(tStart).Nanoseconds(),
						) / float64(reps) / 1e6
					}
				}

				res.RecMs = &ms
				res.VRec = &hasilRek
			}
		}
	}

	return res
}

// 3. INFORMASI DATASET

func handleInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(InfoResponse{
		TotalRows: len(weights),
		Filename:  "data_knapsack.csv",
	})
}

// 4. API UNTUK MENJALANKAN PENGUJIAN

func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	var req RunRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.N > len(weights) {
		req.N = len(weights)
	}

	if req.N < 1 {
		req.N = 1
	}

	if req.W < 1 {
		req.W = 500
	}

	if req.MaxRec <= 0 {
		req.MaxRec = len(weights)
	}

	if req.Tmo <= 0 {
		req.Tmo = 5
	}

	result := runSingleCase(
		req.N,
		req.W,
		req.UseIt,
		req.UseRec,
		req.MaxRec,
		req.Tmo,
	)

	resp := RunResponse{
		N:             req.N,
		W:             req.W,
		ItMs:          result.ItMs,
		RecMs:         result.RecMs,
		RecNote:       result.RecNote,
		RecCalls:      result.RecCalls,
		VIt:           result.VIt,
		VRec:          result.VRec,
		SelectedCount: result.SelectedCount,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// 5. MAIN PROGRAM

func main() {
	if err := loadDataset("data_knapsack.csv"); err != nil {
		fmt.Println(
			"Gagal memuat data_knapsack.csv:", err,
		)
		return
	}

	fmt.Printf(
		"Berhasil memuat %d data dari data_knapsack.csv\n",
		len(weights),
	)

	fmt.Println("Dataset menggunakan urutan asli CSV.")
	fmt.Println("Buka browser: http://localhost:8080")
	fmt.Println("Tekan Ctrl+C untuk menghentikan server.")

	http.Handle("/", http.FileServer(http.Dir(".")))
	http.HandleFunc("/api/info", handleInfo)
	http.HandleFunc("/api/run", handleRun)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}
