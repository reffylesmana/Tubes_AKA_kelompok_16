package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math/rand"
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
	W            int          `json:"W"`
	ClockMedMs   float64      `json:"clockMedMs"`
	ClockMaxMs   float64      `json:"clockMaxMs"`
	AnggaranMs   float64      `json:"anggaranMs"`
	RangkaianIt  int          `json:"rangkaianIt"`
	RangkaianRec int          `json:"rangkaianRec"`
	Peringatan   string       `json:"peringatan"`
	Rows         []BarisHasil `json:"rows"`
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

// 2. PENGUKURAN WAKTU
//
// Dua masalah pada komputer biasa:
//  1. Jam sistem (terutama Windows) hanya memperbarui pembacaan tiap beberapa
//     milidetik (tick), dan selangnya berubah-ubah.
//  2. Kecepatan CPU berubah-ubah selama pengujian (turbo, suhu, program lain),
//     bisa sampai 2 kali lipat. Jika tiap n diukur terpisah, n yang kebetulan
//     diukur saat CPU lambat akan tampak lebih lambat dari n yang lebih besar.
//
// Solusi: algoritma dijalankan SATU RANGKAIAN penuh untuk n terbesar, dan jam
// dibaca pada tiap titik n (waktu kumulatif sejak awal pengisian tabel).
// Dalam satu rangkaian, waktu untuk n yang lebih besar PASTI tidak lebih kecil,
// berapa pun kecepatan CPU saat itu. Rangkaian ini diulang banyak kali dan
// waktu tiap titik dirata-rata. Rata-rata dari barisan yang tidak pernah turun
// juga tidak pernah turun. Pengulangan banyak menghilangkan galat pembulatan
// jam, karena awal tiap rangkaian diberi jeda acak (kerja CPU kosong, bukan
// jam) sehingga posisinya terhadap tick acak dan galat saling meniadakan.
//
// Yang diukur adalah proses pengisian tabel (bagian yang dianalisis sebagai
// n * W); pembuatan tabel dan backtracking tidak ikut diukur.

type jamFn func() time.Duration

var awalJam = time.Now()

func jamNyata() time.Duration {
	return time.Since(awalJam)
}

// ukurResolusiJam mengamati seberapa kasar jam: berputar sampai pembacaan
// berubah, lalu mencatat selisih antar-perubahan.
func ukurResolusiJam(jam jamFn) (medianMs, maksMs float64) {
	var selisih []float64

	batas := jam() + 300*time.Millisecond
	prev := jam()

	for len(selisih) < 100 && jam() < batas {
		now := jam()

		if d := now - prev; d > 0 {
			selisih = append(selisih, float64(d.Nanoseconds())/1e6)
			prev = now
		}
	}

	if len(selisih) == 0 {
		return 0, 0
	}

	sort.Float64s(selisih)

	return selisih[len(selisih)/2], selisih[len(selisih)-1]
}

type pencatat struct {
	titik []int     // nilai n yang dicatat, terurut menaik
	waktu []float64 // waktu kumulatif (ms) pada tiap titik
	jml   int       // jumlah titik yang sudah tercatat
	mulai time.Duration
	jam   jamFn
}

func (p *pencatat) cek(i int) {
	if i == 0 {
		// Selesaikan GC yang mungkin sedang berjalan, lalu mulai jam.
		runtime.GC()
		p.mulai = p.jam()
	} else if p.jml < len(p.titik) && i == p.titik[p.jml] {
		p.waktu[p.jml] = float64((p.jam() - p.mulai).Nanoseconds()) / 1e6
		p.jml++
	}
}

var sinkKosong int

// putarKosong adalah kerja CPU tanpa membaca jam, dipakai sebagai jeda acak.
func putarKosong(n int) {
	x := 0

	for i := 0; i < n; i++ {
		x += i ^ (x >> 3)
	}

	sinkKosong += x
}

// kalibrasiPutar mengembalikan jumlah iterasi putarKosong per nanodetik.
func kalibrasiPutar(jam jamFn, tick time.Duration) float64 {
	n := 1000

	for {
		mulai := jam()
		putarKosong(n)
		el := jam() - mulai

		if el >= 20*tick && el >= 2*time.Millisecond {
			return float64(n) / float64(el.Nanoseconds())
		}

		n *= 2
	}
}

// ukurKumulatif menjalankan satuRangkaian berulang kali selama anggaran
// waktu, lalu mengembalikan rata-rata waktu kumulatif (ms) pada tiap titik
// dan jumlah rangkaian yang dijalankan.
func ukurKumulatif(
	satuRangkaian func(cek func(int)),
	titik []int,
	jam jamFn,
	tick, anggaran time.Duration,
	kecepatan float64,
	acak *rand.Rand,
) ([]float64, int) {

	jumlah := make([]float64, len(titik))
	rangkaian := 0

	mulaiTotal := jam()

	for rangkaian < 5 || jam()-mulaiTotal < anggaran {
		// Jeda acak 0..1 tick lewat kerja CPU (bukan jam).
		putarKosong(int(acak.Float64() * float64(tick.Nanoseconds()) * kecepatan))

		p := &pencatat{
			titik: titik,
			waktu: make([]float64, len(titik)),
			jam:   jam,
		}

		satuRangkaian(p.cek)

		for k := range titik {
			jumlah[k] += p.waktu[k]
		}

		rangkaian++
	}

	for k := range jumlah {
		jumlah[k] /= float64(rangkaian)
	}

	return jumlah, rangkaian
}

// cariTurun mengembalikan indeks titik yang waktunya lebih kecil daripada
// waktu titik sebelumnya yang lebih kecil ukurannya (seharusnya mustahil,
// karena pekerjaan n * W selalu bertambah).
func cariTurun(waktu []float64, sah []bool) []int {
	var bad []int

	maks := -1

	for k := range waktu {
		if !sah[k] {
			continue
		}

		if maks >= 0 && waktu[k] < waktu[maks] {
			bad = append(bad, maks, k)
		}

		if maks < 0 || waktu[k] >= waktu[maks] {
			maks = k
		}
	}

	return bad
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
	jam jamFn,
	tick, anggaran time.Duration,
) ([]BarisHasil, string, int, int) {

	rows := make([]BarisHasil, len(titik))

	timeoutDur := time.Duration(tmo * float64(time.Second))

	// TAHAP 1: Verifikasi (tidak diukur). Setiap n dijalankan satu kali untuk
	// mengambil nilai, jumlah item terpilih, dan jumlah panggilan rekursif.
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

	// TAHAP 2: Pengukuran waktu (lihat penjelasan di atas).
	acak := rand.New(rand.NewSource(time.Now().UnixNano()))
	kecepatan := kalibrasiPutar(jam, tick)

	itMs := make([]float64, len(titik))
	recMs := make([]float64, len(titik))
	itSah := make([]bool, len(titik))
	recSah := make([]bool, len(titik))
	rangkaianIt, rangkaianRec := 0, 0

	if useIt {
		nMax := titik[len(titik)-1]

		waktu, jml := ukurKumulatif(func(cek func(int)) {
			knapsackIteratif(W, weights[:nMax], values[:nMax], cek)
		}, titik, jam, tick, anggaran, kecepatan, acak)

		rangkaianIt = jml

		for k := range titik {
			itMs[k] = waktu[k]
			itSah[k] = true
			ms := waktu[k]
			rows[k].ItMs = &ms
		}
	}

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

			waktu, jml := ukurKumulatif(func(cek func(int)) {
				var c uint64

				knapsackRekursif(
					context.Background(), W,
					weights[:nRec], values[:nRec], nRec, &c, cek,
				)
			}, titikRec, jam, tick, anggaran, kecepatan, acak)

			rangkaianRec = jml

			for j, k := range idxRec {
				recMs[k] = waktu[j]
				recSah[k] = true
				ms := waktu[j]
				rows[k].RecMs = &ms
			}
		}
	}

	// Pemeriksaan akhir (secara konstruksi tidak akan terpicu).
	peringatan := ""

	if len(cariTurun(itMs, itSah)) > 0 || len(cariTurun(recMs, recSah)) > 0 {
		peringatan = "Waktu terdeteksi turun saat n naik; hasil tidak valid, jalankan lagi."
	}

	return rows, peringatan, rangkaianIt, rangkaianRec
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

	med, maks := ukurResolusiJam(jamNyata)

	tick := time.Duration(maks * 1e6)

	// Jam halus: 0,3 detik per algoritma sudah cukup. Jam kasar: 3 detik agar
	// jumlah pengulangan cukup banyak untuk meratakan galat pembulatan jam.
	anggaran := 3 * time.Second

	if tick < 200*time.Microsecond {
		anggaran = 300 * time.Millisecond
	}

	rows, peringatan, rIt, rRec := jalankanProfil(
		titik, req.W, req.UseIt, req.UseRec, req.MaxRec, req.Tmo,
		jamNyata, tick, anggaran,
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ProfilResponse{
		W:            req.W,
		ClockMedMs:   med,
		ClockMaxMs:   maks,
		AnggaranMs:   float64(anggaran.Nanoseconds()) / 1e6,
		RangkaianIt:  rIt,
		RangkaianRec: rRec,
		Peringatan:   peringatan,
		Rows:         rows,
	})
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
