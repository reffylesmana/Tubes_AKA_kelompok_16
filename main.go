package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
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
	weights []int
	values  []int
)

type InfoResponse struct {
	TotalRows int    `json:"totalRows"`
	Filename  string `json:"filename"`
}

type ProfilRequest struct {
	Sizes  []int   `json:"sizes"`
	W      int     `json:"W"`
	UseIt  bool    `json:"useIt"`
	UseRec bool    `json:"useRec"`
	MaxRec int     `json:"maxRec"`
	Tmo    float64 `json:"tmo"`
}

type BarisHasil struct {
	N             int      `json:"n"`
	ItMs          *float64 `json:"itMs"`
	RecMs         *float64 `json:"recMs"`
	RecNote       string   `json:"recNote"`
	RecCalls      uint64   `json:"recCalls"`
	VIt           *int     `json:"vIt"`
	VRec          *int     `json:"vRec"`
	SelectedCount int      `json:"selectedCount"`
}

type ProfilResponse struct {
	W    int          `json:"W"`
	Rows []BarisHasil `json:"rows"`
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

// 2. PENGUKURAN WAKTU: SATU KALI JALAN, DICATAT KUMULATIF
//
// Algoritma dijalankan SEKALI untuk n terbesar. Karena pengisian tabel
// dilakukan item demi item, waktu yang sudah berlalu ketika item ke-n selesai
// adalah waktu untuk menghitung n item pertama. Waktu dicatat pada setiap
// titik uji (misalnya 500, 1000, ..., 5000). Karena jam hanya maju, waktu
// untuk n yang lebih besar PASTI tidak lebih kecil.
//
// Yang diukur adalah proses pengisian tabel (bagian yang dianalisis sebagai
// n * W); pembuatan tabel dan backtracking tidak ikut diukur.

type pencatat struct {
	titik []int     // nilai n yang dicatat, terurut menaik
	waktu []float64 // waktu kumulatif (ms) pada tiap titik
	jml   int       // jumlah titik yang sudah tercatat
	mulai time.Time
}

func barukanPencatat(titik []int) *pencatat {
	return &pencatat{
		titik: titik,
		waktu: make([]float64, len(titik)),
	}
}

func (p *pencatat) cek(i int) {
	if i == 0 {
		// Selesaikan GC yang mungkin sedang berjalan agar tidak
		// mengganggu pengukuran, lalu mulai jam.
		runtime.GC()
		p.mulai = time.Now()
	} else if p.jml < len(p.titik) && i == p.titik[p.jml] {
		p.waktu[p.jml] = float64(
			time.Since(p.mulai).Nanoseconds(),
		) / 1e6
		p.jml++
	}
}

// bersihkanUkuran: unik, terurut menaik, dan dalam rentang dataset.
func bersihkanUkuran(in []int) []int {
	var hasil []int

	for _, n := range in {
		if n >= 1 && n <= len(weights) {
			hasil = append(hasil, n)
		}
	}

	sort.Ints(hasil)

	var unik []int

	for i, n := range hasil {
		if i == 0 || n != hasil[i-1] {
			unik = append(unik, n)
		}
	}

	return unik
}

func jalankanProfil(
	titik []int,
	W int,
	useIt, useRec bool,
	maxRec int,
	tmo float64,
) []BarisHasil {

	rows := make([]BarisHasil, len(titik))

	timeoutDur := time.Duration(tmo * float64(time.Second))

	// TAHAP 1: Verifikasi (tidak diukur). Setiap n dijalankan satu kali untuk
	// mengambil nilai, jumlah item terpilih, dan jumlah panggilan rekursif.
	// Tahap ini sekaligus menjadi pemanasan sebelum pengukuran.
	for k, n := range titik {
		rows[k].N = n

		wSub := weights[:n]
		vSub := values[:n]

		if useIt {
			hasil, terpilih := knapsackIteratif(W, wSub, vSub, nil)
			h := hasil
			rows[k].VIt = &h
			rows[k].SelectedCount = len(terpilih)
		}

		if useRec {
			if n > maxRec {
				rows[k].RecNote = fmt.Sprintf("dilewati (n > %d)", maxRec)
			} else {
				ctx, cancel := context.WithTimeout(
					context.Background(), timeoutDur,
				)

				var calls uint64

				hasil, ok := knapsackRekursif(
					ctx, W, wSub, vSub, n, &calls, nil,
				)
				cancel()

				rows[k].RecCalls = calls

				if !ok {
					rows[k].RecNote = fmt.Sprintf("timeout (> %.1f s)", tmo)
				} else {
					h := hasil
					rows[k].VRec = &h
				}
			}
		}
	}

	// TAHAP 2a: Pengukuran iteratif, satu kali jalan.
	if useIt {
		nMax := titik[len(titik)-1]

		p := barukanPencatat(titik)
		knapsackIteratif(W, weights[:nMax], values[:nMax], p.cek)

		for k := range titik {
			ms := p.waktu[k]
			rows[k].ItMs = &ms
		}
	}

	// TAHAP 2b: Pengukuran rekursif, satu kali jalan.
	if useRec {
		var titikRec []int
		var idxRec []int

		for k, n := range titik {
			if n <= maxRec && rows[k].RecNote == "" {
				titikRec = append(titikRec, n)
				idxRec = append(idxRec, k)
			}
		}

		if len(titikRec) > 0 {
			nRec := titikRec[len(titikRec)-1]

			ctx, cancel := context.WithTimeout(
				context.Background(), timeoutDur,
			)

			p := barukanPencatat(titikRec)

			var calls uint64

			_, ok := knapsackRekursif(
				ctx, W, weights[:nRec], values[:nRec], nRec, &calls, p.cek,
			)
			cancel()

			for j, k := range idxRec {
				if j < p.jml {
					ms := p.waktu[j]
					rows[k].RecMs = &ms
				} else if !ok {
					rows[k].RecNote = fmt.Sprintf("timeout (> %.1f s)", tmo)
				}
			}
		}
	}

	return rows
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

func handleProfil(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ProfilRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	titik := bersihkanUkuran(req.Sizes)

	if len(titik) == 0 {
		http.Error(w, "ukuran input tidak valid", http.StatusBadRequest)
		return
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

	rows := jalankanProfil(
		titik, req.W, req.UseIt, req.UseRec, req.MaxRec, req.Tmo,
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ProfilResponse{W: req.W, Rows: rows})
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
	http.HandleFunc("/api/profil", handleProfil)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}