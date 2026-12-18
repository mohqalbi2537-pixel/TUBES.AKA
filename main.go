package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
	"time"
)

type InfoSiswa struct {
	NomorBaris int    `json:"nomor_baris"`
	Label      string `json:"label"`
}

type HasilBenchmark struct {
	UkuranN       int      `json:"ukuran_n"`
	SiswaA        string   `json:"siswa_a"`
	SiswaB        string   `json:"siswa_b"`
	ContohA       []string `json:"contoh_a"`
	ContohB       []string `json:"contoh_b"`
	PanjangLCS    int      `json:"panjang_lcs"`
	KemiripanPers float64  `json:"kemiripan_pers"`
	WaktuIterMs   float64  `json:"waktu_iter_ms"`
	WaktuRekMs    float64  `json:"waktu_rek_ms"`
	RekursifLewat bool     `json:"rekursif_lewat"`
}

const batasAmanRekursif = 15        
const fileDataset = "StudentsPerformance.csv"

var dataSiswa [1000][]string
var jumlahData int
var datasetSiap bool

func muatDatasetCSV(namaFile string) {
	datasetSiap = false
	jumlahData = 0

	file, statusBuka := os.Open(namaFile)
	if statusBuka != nil {
		fmt.Println("Gagal membuka file:", namaFile)
		return
	}
	defer file.Close()

	pembaca := csv.NewReader(file)
	barisData, statusBaca := pembaca.ReadAll()
	if statusBaca != nil || len(barisData) <= 1 {
		fmt.Println("Gagal membaca isi CSV atau data kosong")
		return
	}

	for i := 1; i < len(barisData) && jumlahData < 1000; i++ {
		dataSiswa[jumlahData] = barisData[i]
		jumlahData++
	}

	datasetSiap = jumlahData > 0
}

func buatDaftarSiswa() []InfoSiswa {
	var daftar [1000]InfoSiswa
	jumlahDaftar := 0

	for i := 0; i < jumlahData && jumlahDaftar < 1000; i++ {
		baris := dataSiswa[i]
		noSiswa := i + 1
		if len(baris) >= 8 {
			nomorTeks := fmt.Sprint(noSiswa)
			gender := strings.TrimSpace(baris[0])
			math := strings.TrimSpace(baris[5])
			read := strings.TrimSpace(baris[6])
			write := strings.TrimSpace(baris[7])

			label := "Siswa #" + nomorTeks + " (" + gender + " | Math:" + math + ", Read:" + read + ", Write:" + write + ")"
			daftar[jumlahDaftar] = InfoSiswa{
				NomorBaris: noSiswa,
				Label:      label,
			}
			jumlahDaftar++
		}
	}

	return daftar[:jumlahDaftar]
}

func bentukUrutanSiswa(nomorSiswa int, targetN int) ([]string, string, bool) {
	if jumlahData == 0 || targetN <= 0 || targetN > 10000 {
		return nil, "", false
	}

	idxUtama := nomorSiswa - 1
	if idxUtama < 0 || idxUtama >= jumlahData {
		idxUtama = 0
	}

	barisUtama := dataSiswa[idxUtama]
	if len(barisUtama) < 8 {
		return nil, "", false
	}

	var nilaiMath, nilaiRead, nilaiWrit int
	fmt.Sscan(strings.TrimSpace(barisUtama[5]), &nilaiMath)
	fmt.Sscan(strings.TrimSpace(barisUtama[6]), &nilaiRead)
	fmt.Sscan(strings.TrimSpace(barisUtama[7]), &nilaiWrit)
	gender := strings.TrimSpace(barisUtama[0])
	grup := strings.TrimSpace(barisUtama[1])
	edukasi := strings.TrimSpace(barisUtama[2])
	lunch := strings.TrimSpace(barisUtama[3])
	persiapan := strings.TrimSpace(barisUtama[4])
	rataTier := (nilaiMath + nilaiRead + nilaiWrit) / 30

	var polaDasar [12]string
	polaDasar[0] = "MK_M" + fmt.Sprint(nilaiMath/10) + "_" + persiapan
	polaDasar[1] = "MK_R" + fmt.Sprint(nilaiRead/10) + "_" + persiapan
	polaDasar[2] = "MK_W" + fmt.Sprint(nilaiWrit/10) + "_" + persiapan
	polaDasar[3] = "MK_M" + fmt.Sprint(nilaiMath/10) + "_DASAR"
	polaDasar[4] = "MK_R" + fmt.Sprint(nilaiRead/10) + "_DASAR"
	polaDasar[5] = "MK_W" + fmt.Sprint(nilaiWrit/10) + "_DASAR"
	polaDasar[6] = "MK_AVG" + fmt.Sprint(rataTier) + "_" + lunch
	polaDasar[7] = "MK_GEN_" + gender + "_" + persiapan
	polaDasar[8] = "MK_GRP_" + grup
	polaDasar[9] = "MK_EDU_" + edukasi
	polaDasar[10] = "MK_MR" + fmt.Sprint((nilaiMath+nilaiRead)/20) + "_" + lunch
	polaDasar[11] = "MK_RW" + fmt.Sprint((nilaiRead+nilaiWrit)/20) + "_" + gender
	jumlahPola := 12

	hasilUrutan := make([]string, targetN)
	for i := 0; i < targetN; i++ {
		kode := polaDasar[i%jumlahPola]
		if i >= jumlahPola {
			tahap := (i/jumlahPola)%8 + 1
			kode = "T" + fmt.Sprint(tahap) + "_" + kode
		}
		hasilUrutan[i] = kode
	}

	namaSiswa := "Siswa #" + fmt.Sprint(idxUtama+1)
	return hasilUrutan, namaSiswa, true
}

func lcsIteratif(a []string, b []string) int {
	n := len(a)
	m := len(b)
	if n > 10000 {
		n = 10000
	}
	if m > 10000 {
		m = 10000
	}
	if n == 0 || m == 0 {
		return 0
	}

	prev := make([]int, m+1)
	curr := make([]int, m+1)

	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			if a[i-1] == b[j-1] {
				curr[j] = prev[j-1] + 1
			} else if prev[j] > curr[j-1] {
				curr[j] = prev[j]
			} else {
				curr[j] = curr[j-1]
			}
		}
		prev, curr = curr, prev
	}

	return prev[m]
}

	

func lcsRekursif(a []string, b []string, i int, j int) int {
	if i == 0 || j == 0 {
		return 0
	} else if a[i-1] == b[j-1] {
		return 1 + lcsRekursif(a, b, i-1, j-1)
	} else {
		kiri := lcsRekursif(a, b, i-1, j)
		kanan := lcsRekursif(a, b, i, j-1)
		if kiri > kanan {
			return kiri
		}
		return kanan
	}
}

func hitungSatuUkuran(siswaA int, siswaB int, n int, mode string) (HasilBenchmark, bool) {
	urutanA, labelA, okA := bentukUrutanSiswa(siswaA, n)
	urutanB, labelB, okB := bentukUrutanSiswa(siswaB, n)
	if !okA || !okB {
		return HasilBenchmark{}, false
	}

	var panjang int
	var durasiIter float64
	var durasiRek float64
	dilewati := false

	if mode == "iteratif" || mode == "keduanya" {
		ulang := 1
		if n <= 5 {
			ulang = 100000
		} else if n <= 15 {
			ulang = 50000
		} else if n <= 200 {
			ulang = 1000
		}
		mulaiIter := time.Now()
		for k := 0; k < ulang; k++ {
			panjang = lcsIteratif(urutanA, urutanB)
		}
		durasiIter = float64(time.Since(mulaiIter).Nanoseconds()) / 1000000.0 / float64(ulang)
	}

	if mode == "rekursif" || mode == "keduanya" {
		if n <= batasAmanRekursif {
			ulangRek := 1
			if n <= 4 {
				ulangRek = 100000
			} else if n <= 8 {
				ulangRek = 50000
			} else if n <= 11 {
				ulangRek = 1000
			}
			var hasilRek int
			mulaiRek := time.Now()
			for k := 0; k < ulangRek; k++ {
				hasilRek = lcsRekursif(urutanA, urutanB, len(urutanA), len(urutanB))
			}
			durasiRek = float64(time.Since(mulaiRek).Nanoseconds()) / 1000000.0 / float64(ulangRek)
			if mode == "rekursif" {
				panjang = hasilRek
			}
		} else {
			dilewati = true
		}
	}

	kemiripan := 0.0
	if n > 0 && !(mode == "rekursif" && dilewati) {
		kemiripan = (float64(panjang) / float64(n)) * 100.0
	}

	batasCuplikan := n
	if batasCuplikan > 6 {
		batasCuplikan = 6
	}

	fmt.Println("Hitung N =", n, "| LCS =", panjang)

	return HasilBenchmark{
		UkuranN:       n,
		SiswaA:        labelA,
		SiswaB:        labelB,
		ContohA:       urutanA[:batasCuplikan],
		ContohB:       urutanB[:batasCuplikan],
		PanjangLCS:    panjang,
		KemiripanPers: kemiripan,
		WaktuIterMs:   durasiIter,
		WaktuRekMs:    durasiRek,
		RekursifLewat: dilewati,
	}, true
}

func halamanUtama(w http.ResponseWriter, r *http.Request) {
	tmpl, statusTmpl := template.ParseFiles("index.html")
	if statusTmpl != nil {
		http.Error(w, "Template index.html tidak ditemukan", http.StatusInternalServerError)
	} else {
		tmpl.Execute(w, nil)
	}
}

func apiSiswa(w http.ResponseWriter, r *http.Request) {
	if !datasetSiap {
		http.Error(w, "Dataset CSV belum siap", http.StatusInternalServerError)
	} else {
		daftar := buatDaftarSiswa()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(daftar)
	}
}

func apiBenchmark(w http.ResponseWriter, r *http.Request) {
	if !datasetSiap {
		http.Error(w, "Dataset CSV belum siap", http.StatusInternalServerError)
	} else {
		mode := r.URL.Query().Get("mode")
		if mode == "" {
			mode = "keduanya"
		}

		var siswaA int
		jumlahBacaA, statusA := fmt.Sscan(strings.TrimSpace(r.URL.Query().Get("siswa_a")), &siswaA)
		if statusA != nil || jumlahBacaA != 1 || siswaA <= 0 {
			siswaA = 1
		}

		var siswaB int
		jumlahBacaB, statusB := fmt.Sscan(strings.TrimSpace(r.URL.Query().Get("siswa_b")), &siswaB)
		if statusB != nil || jumlahBacaB != 1 || siswaB <= 0 {
			siswaB = 2
		}

		var daftarN [50]int
		jumlahN := 0

		daftarStr := r.URL.Query().Get("sizes")
		if daftarStr != "" {
			potongan := strings.Split(daftarStr, ",")
			for i := 0; i < len(potongan) && jumlahN < 50; i++ {
				var angka int
				jumlahBaca, statusAngka := fmt.Sscan(strings.TrimSpace(potongan[i]), &angka)
				if statusAngka == nil && jumlahBaca == 1 && angka > 0 {
					daftarN[jumlahN] = angka
					jumlahN++
				}
			}
		} else {
			nStr := r.URL.Query().Get("n")
			var angka int
			jumlahBaca, statusAngka := fmt.Sscan(strings.TrimSpace(nStr), &angka)
			if statusAngka == nil && jumlahBaca == 1 && angka > 0 {
				daftarN[jumlahN] = angka
				jumlahN++
			}
		}

		if jumlahN == 0 {
			daftarN[0] = 1
			daftarN[1] = 10
			daftarN[2] = 15
			jumlahN = 3
		}

		var hasilList [50]HasilBenchmark
		jumlahHasil := 0

		for i := 0; i < jumlahN && jumlahHasil < 50; i++ {
			item, berhasil := hitungSatuUkuran(siswaA, siswaB, daftarN[i], mode)
			if berhasil {
				hasilList[jumlahHasil] = item
				jumlahHasil++
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(hasilList[:jumlahHasil])
	}
}

func main() {
	muatDatasetCSV(fileDataset)

	http.HandleFunc("/", halamanUtama)
	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "style.css")
	})
	http.HandleFunc("/api/siswa", apiSiswa)
	http.HandleFunc("/api/benchmark", apiBenchmark)

	fmt.Println("Server web berjalan di http://localhost:8081")
	statusServer := http.ListenAndServe(":8081", nil)
	if statusServer != nil {
		fmt.Println("Server berhenti:", statusServer)
	}
}
