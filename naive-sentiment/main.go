package main

import (
	"encoding/csv"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const namaFile = "amazon_products.csv"

const maksBaris = 100000

var judul []string
var rating []float64
var sumberData string

func main() {
	bacaDataset()

	http.HandleFunc("/", halamanUtama)
	http.HandleFunc("/hasil", halamanHasil)
	http.HandleFunc("/langkah", halamanLangkah)
	http.HandleFunc("/skala", halamanSkala)

	fmt.Println("Server berjalan, buka http://localhost:8080")
	fmt.Println("Tekan Ctrl+C untuk berhenti")
	http.ListenAndServe(":8080", nil)
}

func bacaDataset() {
	file, err := os.Open(namaFile)
	if err != nil {
		fmt.Println("File", namaFile, "tidak ditemukan, memakai data contoh")
		buatDataContoh()
		return
	}
	defer file.Close()

	pembaca := csv.NewReader(file)
	pembaca.LazyQuotes = true
	pembaca.FieldsPerRecord = -1

	header, err := pembaca.Read()
	if err != nil {
		fmt.Println("Gagal membaca header CSV, memakai data contoh")
		buatDataContoh()
		return
	}

	kolomJudul := -1
	kolomRating := -1
	for k := 0; k < len(header); k++ {
		if header[k] == "title" {
			kolomJudul = k
		}
		if header[k] == "stars" {
			kolomRating = k
		}
	}
	if kolomJudul == -1 {
		fmt.Println("Kolom title tidak ditemukan, memakai data contoh")
		buatDataContoh()
		return
	}

	fmt.Println("Membaca dataset...")
	for {
		if maksBaris != 0 && len(judul) >= maksBaris {
			break
		}
		baris, err := pembaca.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		if kolomJudul >= len(baris) {
			continue
		}

		judul = append(judul, strings.ToLower(baris[kolomJudul]))

		nilai := 0.0
		if kolomRating != -1 && kolomRating < len(baris) {
			nilai, _ = strconv.ParseFloat(baris[kolomRating], 64)
		}
		rating = append(rating, nilai)
	}
	sumberData = namaFile
	fmt.Println("Selesai, jumlah judul:", len(judul))
}

func buatDataContoh() {
	contoh := []string{
		"Premium Leather Wallet for Men",
		"Cheap Phone Case Clear Plastic",
		"Durable Running Shoes for Women",
		"Comfortable Office Chair with Lumbar Support",
		"Best Coffee Maker 12 Cup",
		"Used Laptop Stand Aluminium",
		"Broken Screen Repair Kit for iPhone",
		"Luxury Bed Sheets Queen Size",
		"Damaged Box Wireless Earbuds",
		"Perfect Gift Water Bottle BPA Free",
		"Refurbished Smart Watch Black",
		"Soft Throw Pillow Cover Set of 2",
		"Heavy Duty Dog Leash",
		"Portable Desk Lamp USB Charging",
		"Replacement Filter for Coffee Maker",
		"Waterproof Backpack Large Capacity",
		"Classic Kitchen Knife Set",
		"Lightweight Yoga Mat Non Slip",
		"Best Seller Cheap Earbuds",
		"Premium Durable Phone Case",
	}
	nilai := []float64{4.5, 3.2, 4.4, 4.1, 4.6, 3.8, 3.0, 4.7, 3.1, 4.5, 3.6, 4.2, 4.3, 4.0, 3.9, 4.4, 4.6, 4.2, 3.4, 4.5}

	for ulang := 0; ulang < 1000; ulang++ {
		for k := 0; k < len(contoh); k++ {
			judul = append(judul, strings.ToLower(contoh[k]))
			rating = append(rating, nilai[k])
		}
	}
	sumberData = "data contoh (bukan data asli Amazon)"
}

func ukurIteratif(data []string, kata string, ulang int) (float64, int) {
	total := 0
	mulai := time.Now()
	for u := 0; u < ulang; u++ {
		for k := 0; k < len(data); k++ {
			total += naiveIteratif(data[k], kata)
		}
	}
	waktu := time.Since(mulai).Seconds() * 1000 / float64(ulang)
	return waktu, total
}

func ukurRekursif(data []string, kata string, ulang int) (float64, int) {
	total := 0
	mulai := time.Now()
	for u := 0; u < ulang; u++ {
		for k := 0; k < len(data); k++ {
			total += naiveRekursif(data[k], kata, 0, 0)
		}
	}
	waktu := time.Since(mulai).Seconds() * 1000 / float64(ulang)
	return waktu, total
}

func totalKarakter(data []string) int {
	total := 0
	for k := 0; k < len(data); k++ {
		total += len(data[k])
	}
	return total
}

const gaya = `<style>
body { font-family: Arial, sans-serif; max-width: 1000px; margin: 20px auto; padding: 0 15px; line-height: 1.5; }
h1 { color: #1a3c6e; }
table { border-collapse: collapse; width: 100%; margin: 15px 0; }
th, td { border: 1px solid #999; padding: 6px 10px; text-align: left; }
th { background: #1a3c6e; color: white; }
input[type=text] { width: 100%; padding: 8px; font-size: 16px; box-sizing: border-box; }
input[type=number] { padding: 8px; font-size: 16px; width: 100px; }
button { background: #1a3c6e; color: white; border: none; padding: 10px 20px; font-size: 16px; cursor: pointer; margin-top: 10px; }
.kotak { background: #eef3fa; padding: 15px; border-left: 5px solid #1a3c6e; margin: 15px 0; }
.menang { color: green; font-weight: bold; }
pre { background: #f4f4f4; padding: 10px; overflow-x: auto; font-size: 13px; }
.dua { display: flex; gap: 15px; flex-wrap: wrap; }
.dua div { flex: 1; min-width: 300px; }
.judulbesar { font-size: 34px; color: #1a3c6e; margin: 10px 0 5px; }
.angka { display: flex; flex-wrap: wrap; gap: 15px; margin: 15px 0; }
.angka div { flex: 1; min-width: 180px; border-top: 3px solid #1a3c6e; padding-top: 5px; }
.angka b { display: block; font-size: 28px; }
.angka span { font-size: 14px; color: #555; }
.merah { color: #e4002b; }
.batang { display: flex; align-items: center; gap: 8px; margin: 2px 0; font-size: 14px; }
.batang i { display: block; height: 14px; }
.bi { background: #1a3c6e; }
.br { background: #e4002b; }
.legenda span { display: inline-block; width: 14px; height: 14px; margin: 0 5px 0 15px; vertical-align: middle; }
svg { width: 100%; height: auto; background: #fafafa; border: 1px solid #ddd; }
@media (max-width: 700px) { table { display: block; overflow-x: auto; white-space: nowrap; } }
</style>`

func tulisAtas(w http.ResponseWriter, judulHalaman string) {
	fmt.Fprint(w, "<!DOCTYPE html><html><head><meta charset='utf-8'>")
	fmt.Fprint(w, "<meta name='viewport' content='width=device-width, initial-scale=1'>")
	fmt.Fprint(w, "<title>"+judulHalaman+"</title>"+gaya+"</head><body>")
	fmt.Fprint(w, "<h1>"+judulHalaman+"</h1>")
	fmt.Fprint(w, "<p><a href='/'>Beranda</a> | <a href='/langkah'>Langkah demi Langkah</a> | <a href='/skala'>Uji Skalabilitas</a></p>")
}

func tulisBawah(w http.ResponseWriter) {
	fmt.Fprint(w, "<hr><p>Tugas Besar Analisis Kompleksitas Algoritma. Dataset: Amazon Products Dataset 2023 (Kaggle).</p></body></html>")
}

func halamanUtama(w http.ResponseWriter, r *http.Request) {
	tulisAtas(w, "Deteksi Kata Sentimen: Iteratif vs Rekursif")

	fmt.Fprint(w, "<div class='kotak'>")
	fmt.Fprintf(w, "<b>Sumber data:</b> %s<br>", sumberData)
	fmt.Fprintf(w, "<b>Jumlah judul produk:</b> %d<br>", len(judul))
	terpanjang := 0
	for k := 0; k < len(judul); k++ {
		if len(judul[k]) > terpanjang {
			terpanjang = len(judul[k])
		}
	}
	fmt.Fprintf(w, "<b>Total karakter (n):</b> %d<br>", totalKarakter(judul))
	fmt.Fprintf(w, "<b>Judul terpanjang:</b> %d karakter<br>", terpanjang)
	fmt.Fprint(w, "<b>Algoritma:</b> Naive String Matching, kompleksitas O(n*m)")
	fmt.Fprint(w, "</div>")

	fmt.Fprint(w, `<form action="/hasil" method="get">
		<p><b>Kata sentimen positif</b> (pisahkan dengan koma)<br>
		<input type="text" name="positif" value="best, premium, durable, comfortable, perfect, luxury"></p>
		<p><b>Kata sentimen negatif</b> (pisahkan dengan koma)<br>
		<input type="text" name="negatif" value="cheap, broken, used, damaged, refurbished, replacement"></p>
		<p><b>Jumlah pengulangan</b> (waktu diambil rata-ratanya)<br>
		<input type="number" name="ulang" value="5" min="1" max="50"></p>
		<button type="submit">Bandingkan</button>
	</form>`)

	tulisBawah(w)
}

func pisahKata(isian string) []string {
	var hasil []string
	potongan := strings.Split(isian, ",")
	for k := 0; k < len(potongan); k++ {
		kata := strings.ToLower(strings.TrimSpace(potongan[k]))
		if kata != "" {
			hasil = append(hasil, kata)
		}
	}
	return hasil
}

func halamanHasil(w http.ResponseWriter, r *http.Request) {
	positif := pisahKata(r.FormValue("positif"))
	negatif := pisahKata(r.FormValue("negatif"))
	ulang, err := strconv.Atoi(r.FormValue("ulang"))
	if err != nil || ulang < 1 || ulang > 50 {
		ulang = 5
	}

	var semuaKata []string
	var jenisKata []string
	for k := 0; k < len(positif); k++ {
		semuaKata = append(semuaKata, positif[k])
		jenisKata = append(jenisKata, "Positif")
	}
	for k := 0; k < len(negatif); k++ {
		semuaKata = append(semuaKata, negatif[k])
		jenisKata = append(jenisKata, "Negatif")
	}

	banyakKata := len(semuaKata)
	kemunculan := make([]int, banyakKata)
	produk := make([]int, banyakKata)
	rataRating := make([]float64, banyakKata)
	perbandingan := make([]int, banyakKata)
	pergeseran := make([]int, banyakKata)
	waktuIteratif := make([]float64, banyakKata)
	waktuRekursif := make([]float64, banyakKata)
	hasilSama := make([]bool, banyakKata)

	totalIteratif := 0.0
	totalRekursif := 0.0
	totalPerbandingan := 0
	menangIteratif := 0
	menangRekursif := 0
	waktuTerbesar := 0.0

	for k := 0; k < banyakKata; k++ {
		kata := semuaKata[k]
		jumlahRating := 0.0
		for d := 0; d < len(judul); d++ {
			ketemu := naiveIteratif(judul[d], kata)
			if ketemu > 0 {
				kemunculan[k] += ketemu
				produk[k]++
				jumlahRating += rating[d]
			}
			perbandingan[k] += hitungPerbandingan(judul[d], kata)
			if len(judul[d]) >= len(kata) {
				pergeseran[k] += len(judul[d]) - len(kata) + 1
			}
		}
		if produk[k] > 0 {
			rataRating[k] = jumlahRating / float64(produk[k])
		}

		wi, hi := ukurIteratif(judul, kata, ulang)
		wr, hr := ukurRekursif(judul, kata, ulang)
		waktuIteratif[k] = wi
		waktuRekursif[k] = wr
		hasilSama[k] = hi == hr
		totalIteratif += wi
		totalRekursif += wr
		totalPerbandingan += perbandingan[k]
		if wi < wr {
			menangIteratif++
		} else if wr < wi {
			menangRekursif++
		}
		if wi > waktuTerbesar {
			waktuTerbesar = wi
		}
		if wr > waktuTerbesar {
			waktuTerbesar = wr
		}
	}

	tulisAtas(w, "Hasil Perbandingan")

	if banyakKata == 0 || totalIteratif == 0 || totalRekursif == 0 {
		fmt.Fprint(w, "<p>Masukkan minimal satu kata sentimen.</p>")
		tulisBawah(w)
		return
	}

	pemenang := ""
	if totalIteratif < totalRekursif {
		pemenang = fmt.Sprintf("Iteratif %.2fx lebih cepat", totalRekursif/totalIteratif)
	} else if totalRekursif < totalIteratif {
		pemenang = fmt.Sprintf("Rekursif %.2fx lebih cepat", totalIteratif/totalRekursif)
	} else {
		pemenang = "Iteratif dan rekursif sama cepat"
	}
	n := totalKarakter(judul)
	fmt.Fprintf(w, "<div class='judulbesar'><b>%s</b></div>", pemenang)
	fmt.Fprintf(w, "<p>Total waktu rata-rata untuk %d kata pada %d judul (%d karakter teks), setiap kata diukur %d kali. ", banyakKata, len(judul), n, ulang)
	fmt.Fprintf(w, "Iteratif unggul pada %d kata, rekursif unggul pada %d kata. Jumlah perbandingan huruf sama untuk keduanya.</p>", menangIteratif, menangRekursif)

	fmt.Fprint(w, "<div class='angka'>")
	fmt.Fprintf(w, "<div><b>%.1f ms</b><span>Iteratif, total</span></div>", totalIteratif)
	fmt.Fprintf(w, "<div><b class='merah'>%.1f ms</b><span>Rekursif, total</span></div>", totalRekursif)
	fmt.Fprintf(w, "<div><b>%d</b><span>Perbandingan huruf (per versi)</span></div>", totalPerbandingan)
	fmt.Fprintf(w, "<div><b>%.2f</b><span>Perbandingan per karakter teks per kata (maks. m)</span></div>", float64(totalPerbandingan)/float64(n)/float64(banyakKata))
	fmt.Fprint(w, "</div>")

	fmt.Fprint(w, "<h2>Grafik Waktu per Kata</h2>")
	fmt.Fprint(w, "<p class='legenda'><span class='bi'></span>Iteratif <span class='br'></span>Rekursif</p>")
	for k := 0; k < banyakKata; k++ {
		lebarI := waktuIteratif[k] / waktuTerbesar * 75
		lebarR := waktuRekursif[k] / waktuTerbesar * 75
		fmt.Fprintf(w, "<p style='margin:10px 0 0'><b>%s</b></p>", html.EscapeString(semuaKata[k]))
		fmt.Fprintf(w, "<div class='batang'><i class='bi' style='width:%.1f%%'></i>%.2f ms</div>", lebarI, waktuIteratif[k])
		fmt.Fprintf(w, "<div class='batang'><i class='br' style='width:%.1f%%'></i>%.2f ms</div>", lebarR, waktuRekursif[k])
	}

	fmt.Fprint(w, "<h2>Tabel Hasil</h2>")
	fmt.Fprint(w, "<table><tr><th>Kata</th><th>Sentimen</th><th>Kemunculan</th><th>Jumlah Produk</th>")
	fmt.Fprint(w, "<th>Rata-rata Rating</th><th>m</th><th>Pergeseran</th><th>Batas Terburuk</th><th>Perbandingan Huruf</th><th>Iteratif (ms)</th><th>Rekursif (ms)</th><th>Lebih Cepat</th></tr>")
	for k := 0; k < banyakKata; k++ {
		lebihCepat := "Sama"
		if waktuIteratif[k] < waktuRekursif[k] {
			lebihCepat = "Iteratif"
		} else if waktuRekursif[k] < waktuIteratif[k] {
			lebihCepat = "Rekursif"
		}
		if !hasilSama[k] {
			lebihCepat = "HASIL BERBEDA!"
		}
		m := len(semuaKata[k])
		fmt.Fprintf(w, "<tr><td><b>%s</b></td><td>%s</td><td>%d</td><td>%d</td><td>%.2f</td><td>%d</td><td>%d</td><td>%d</td><td>%d</td><td>%.3f</td><td>%.3f</td><td class='menang'>%s</td></tr>",
			html.EscapeString(semuaKata[k]), jenisKata[k], kemunculan[k], produk[k], rataRating[k], m, pergeseran[k], pergeseran[k]*m, perbandingan[k], waktuIteratif[k], waktuRekursif[k], lebihCepat)
	}
	fmt.Fprintf(w, "<tr><th colspan='9'>TOTAL</th><th>%.3f</th><th>%.3f</th><th></th></tr></table>", totalIteratif, totalRekursif)

	fmt.Fprint(w, "<div class='kotak'><b>Pengecekan:</b> ")
	if totalIteratif < totalRekursif {
		fmt.Fprintf(w, "<b>ITERATIF UNGGUL</b>, lebih cepat %.2f kali dibanding rekursif ", totalRekursif/totalIteratif)
	} else if totalRekursif < totalIteratif {
		fmt.Fprintf(w, "<b>REKURSIF UNGGUL</b>, lebih cepat %.2f kali dibanding iteratif ", totalIteratif/totalRekursif)
	} else {
		fmt.Fprint(w, "<b>SAMA CEPAT</b> ")
	}
	fmt.Fprintf(w, "(iteratif menang di %d kata, rekursif menang di %d kata, dari %d kata). ", menangIteratif, menangRekursif, banyakKata)
	fmt.Fprint(w, "Jumlah perbandingan huruf kedua versi sama, jadi kompleksitasnya sama O(n*m). ")
	fmt.Fprint(w, "Rekursif lebih lambat karena setiap langkah harus memanggil fungsi baru (membuat stack frame), ")
	fmt.Fprint(w, "sedangkan iteratif cukup mengulang loop di dalam satu fungsi.</div>")

	fmt.Fprint(w, "<h2>Kompleksitas</h2><table>")
	fmt.Fprint(w, "<tr><th></th><th>Iteratif</th><th>Rekursif</th></tr>")
	fmt.Fprint(w, "<tr><td>Kasus terburuk</td><td>O(n*m)</td><td>O(n*m)</td></tr>")
	fmt.Fprint(w, "<tr><td>Kasus terbaik</td><td>O(n)</td><td>O(n)</td></tr>")
	fmt.Fprint(w, "<tr><td>Memori tambahan</td><td>O(1)</td><td>O(n*m) untuk call stack (terburuk)</td></tr></table>")

	tulisBawah(w)
}

func halamanSkala(w http.ResponseWriter, r *http.Request) {
	kata := strings.ToLower(strings.TrimSpace(r.FormValue("kata")))
	if kata == "" {
		kata = "broken"
	}
	ulang, err := strconv.Atoi(r.FormValue("ulang"))
	if err != nil || ulang < 1 || ulang > 50 {
		ulang = 5
	}

	tulisAtas(w, "Uji Skalabilitas: Waktu terhadap Ukuran Data")
	fmt.Fprint(w, "<p>Satu kata dicari pada potongan data yang makin besar (10%, 25%, 50%, 75%, 100%). ")
	fmt.Fprint(w, "Pada O(n*m) dengan m tetap, waktu kedua versi naik linear terhadap n. Jarak antara dua garis adalah biaya tambahan pemanggilan fungsi rekursif.</p>")
	fmt.Fprintf(w, `<form action="/skala" method="get">
		<p>Kata: <input type="text" name="kata" value="%s" style="width:250px"> &nbsp;
		Pengulangan: <input type="number" name="ulang" value="%d" min="1" max="50"></p>
		<button type="submit">Jalankan uji skala</button></form>`, html.EscapeString(kata), ulang)

	persen := []int{10, 25, 50, 75, 100}
	nilaiN := make([]int, len(persen))
	waktuI := make([]float64, len(persen))
	waktuR := make([]float64, len(persen))
	banyakJudul := make([]int, len(persen))
	menangI := 0
	waktuMaks := 0.0

	for k := 0; k < len(persen); k++ {
		banyak := len(judul) * persen[k] / 100
		if banyak < 1 {
			banyak = 1
		}
		data := judul[:banyak]
		banyakJudul[k] = banyak
		nilaiN[k] = totalKarakter(data)
		waktuI[k], _ = ukurIteratif(data, kata, ulang)
		waktuR[k], _ = ukurRekursif(data, kata, ulang)
		if waktuI[k] < waktuR[k] {
			menangI++
		}
		if waktuI[k] > waktuMaks {
			waktuMaks = waktuI[k]
		}
		if waktuR[k] > waktuMaks {
			waktuMaks = waktuR[k]
		}
	}
	if waktuMaks == 0 {
		waktuMaks = 1
	}

	akhir := len(persen) - 1
	fmt.Fprintf(w, "<p>Kata \"%s\" (m = %d). Pada n = %d karakter: iteratif %.2f ms, rekursif %.2f ms.</p>",
		html.EscapeString(kata), len(kata), nilaiN[akhir], waktuI[akhir], waktuR[akhir])

	lebar := 900.0
	tinggi := 360.0
	kiri := 60.0
	kanan := 45.0
	atas := 20.0
	bawah := 50.0
	skalaY := waktuMaks * 1.1
	nMaks := float64(nilaiN[akhir])

	fmt.Fprintf(w, "<svg viewBox='0 0 %.0f %.0f'>", lebar, tinggi)
	for g := 0; g <= 4; g++ {
		nilai := skalaY * float64(g) / 4
		y := tinggi - bawah - nilai/skalaY*(tinggi-atas-bawah)
		fmt.Fprintf(w, "<line x1='%.0f' x2='%.0f' y1='%.1f' y2='%.1f' stroke='#ddd'/>", kiri, lebar-kanan, y, y)
		fmt.Fprintf(w, "<text x='%.0f' y='%.1f' font-size='12' text-anchor='end' fill='#555'>%.1f</text>", kiri-8, y+4, nilai)
	}
	fmt.Fprintf(w, "<text x='%.0f' y='14' font-size='12' fill='#555'>ms</text>", kiri)
	fmt.Fprintf(w, "<text x='%.0f' y='%.0f' font-size='12' text-anchor='end' fill='#555'>n = jumlah karakter teks</text>", lebar-kanan, tinggi-8)

	titikI := ""
	titikR := ""
	for k := 0; k < len(persen); k++ {
		x := kiri + float64(nilaiN[k])/nMaks*(lebar-kiri-kanan)
		yI := tinggi - bawah - waktuI[k]/skalaY*(tinggi-atas-bawah)
		yR := tinggi - bawah - waktuR[k]/skalaY*(tinggi-atas-bawah)
		titikI += fmt.Sprintf("%.1f,%.1f ", x, yI)
		titikR += fmt.Sprintf("%.1f,%.1f ", x, yR)
		fmt.Fprintf(w, "<text x='%.1f' y='%.0f' font-size='12' text-anchor='middle' fill='#555'>%d rb</text>", x, tinggi-bawah+18, nilaiN[k]/1000)
	}
	fmt.Fprintf(w, "<polyline points='%s' fill='none' stroke='#1a3c6e' stroke-width='3'/>", titikI)
	fmt.Fprintf(w, "<polyline points='%s' fill='none' stroke='#e4002b' stroke-width='3'/>", titikR)
	for k := 0; k < len(persen); k++ {
		x := kiri + float64(nilaiN[k])/nMaks*(lebar-kiri-kanan)
		yI := tinggi - bawah - waktuI[k]/skalaY*(tinggi-atas-bawah)
		yR := tinggi - bawah - waktuR[k]/skalaY*(tinggi-atas-bawah)
		fmt.Fprintf(w, "<circle cx='%.1f' cy='%.1f' r='5' fill='#1a3c6e'/>", x, yI)
		fmt.Fprintf(w, "<circle cx='%.1f' cy='%.1f' r='5' fill='#e4002b'/>", x, yR)
	}
	fmt.Fprint(w, "</svg>")
	fmt.Fprint(w, "<p class='legenda'><span class='bi'></span>Iteratif <span class='br'></span>Rekursif</p>")

	fmt.Fprint(w, "<table><tr><th>Data</th><th>Jumlah Judul</th><th>n (karakter)</th><th>Iteratif (ms)</th><th>Rekursif (ms)</th><th>Rekursif / Iteratif</th><th>Lebih Cepat</th></tr>")
	for k := 0; k < len(persen); k++ {
		lebihCepat := "Sama"
		if waktuI[k] < waktuR[k] {
			lebihCepat = "Iteratif"
		} else if waktuR[k] < waktuI[k] {
			lebihCepat = "Rekursif"
		}
		rasio := 0.0
		if waktuI[k] > 0 {
			rasio = waktuR[k] / waktuI[k]
		}
		fmt.Fprintf(w, "<tr><td>%d%%</td><td>%d</td><td>%d</td><td>%.3f</td><td>%.3f</td><td>%.2fx</td><td class='menang'>%s</td></tr>",
			persen[k], banyakJudul[k], nilaiN[k], waktuI[k], waktuR[k], rasio, lebihCepat)
	}
	fmt.Fprint(w, "</table>")

	fmt.Fprint(w, "<div class='kotak'><b>Pengecekan:</b> ")
	if menangI*2 > len(persen) {
		fmt.Fprintf(w, "<b>ITERATIF UNGGUL</b> di %d dari %d ukuran data. ", menangI, len(persen))
	} else if menangI*2 < len(persen) {
		fmt.Fprintf(w, "<b>REKURSIF UNGGUL</b> di %d dari %d ukuran data. ", len(persen)-menangI, len(persen))
	} else {
		fmt.Fprint(w, "<b>SEIMBANG</b>. ")
	}
	if nilaiN[0] > 0 && waktuI[0] > 0 && waktuR[0] > 0 {
		fmt.Fprintf(w, "Saat n naik %.1f kali (dari 10%% ke 100%%), waktu iteratif naik %.1f kali dan rekursif naik %.1f kali, ",
			float64(nilaiN[akhir])/float64(nilaiN[0]), waktuI[akhir]/waktuI[0], waktuR[akhir]/waktuR[0])
		fmt.Fprint(w, "jadi waktu kedua versi naik kira-kira sebanding dengan n (linear).")
	}
	fmt.Fprint(w, "</div>")

	tulisBawah(w)
}

func halamanLangkah(w http.ResponseWriter, r *http.Request) {
	teks := strings.ToLower(r.FormValue("teks"))
	pola := strings.ToLower(r.FormValue("pola"))
	if teks == "" {
		teks = "cheap case, not cheap"
	}
	if pola == "" {
		pola = "cheap"
	}
	if len(teks) > 60 {
		teks = teks[:60]
	}
	if len(pola) > 15 {
		pola = pola[:15]
	}

	tulisAtas(w, "Langkah demi Langkah")
	fmt.Fprintf(w, `<form action="/langkah" method="get">
		<p>Teks: <input type="text" name="teks" value="%s"></p>
		<p>Pola: <input type="text" name="pola" value="%s"></p>
		<button type="submit">Tampilkan</button></form>`, html.EscapeString(teks), html.EscapeString(pola))

	fmt.Fprintf(w, "<p>n = %d, m = %d, jumlah posisi geser = n - m + 1 = %d</p>", len(teks), len(pola), len(teks)-len(pola)+1)

	fmt.Fprint(w, "<div class='dua'>")

	catatan = nil
	langkahIteratif(teks, pola)
	fmt.Fprint(w, "<div><h2>Iteratif</h2><p>Hanya 1 fungsi yang berjalan. Nilai i dan j diganti terus.</p><pre>")
	for k := 0; k < len(catatan); k++ {
		fmt.Fprintln(w, html.EscapeString(catatan[k]))
	}
	fmt.Fprint(w, "</pre></div>")

	catatan = nil
	langkahRekursif(teks, pola, 0, 0, 0)
	fmt.Fprint(w, "<div><h2>Rekursif</h2><p>Setiap garis | adalah pemanggilan yang masih menunggu di call stack. Semakin ke kanan, semakin dalam.</p><pre>")
	for k := 0; k < len(catatan); k++ {
		fmt.Fprintln(w, html.EscapeString(catatan[k]))
	}
	fmt.Fprint(w, "</pre></div>")

	fmt.Fprint(w, "</div>")

	n := len(teks)
	m := len(pola)
	geser := n - m + 1
	if geser < 0 {
		geser = 0
	}
	fmt.Fprint(w, "<h2>Perhitungan Manual: Sum of Ci</h2><div class='kotak'><pre>")
	fmt.Fprintln(w, "Ci = banyak perbandingan huruf di posisi i")
	total := 0
	rincian := ""
	for i := 0; i <= n-m; i++ {
		ci := hitungPerbandingan(teks[i:i+m], pola)
		fmt.Fprintf(w, "i = %d  ->  C%d = %d\n", i, i, ci)
		total += ci
		if i > 0 {
			rincian += " + "
		}
		rincian += strconv.Itoa(ci)
	}
	fmt.Fprintf(w, "\nsum Ci = %s = %d\n\n", rincian, total)
	fmt.Fprintf(w, "Terbaik  :  sum(i=0..n-m) 1               = n - m + 1       = %d\n", geser)
	fmt.Fprintf(w, "Terburuk :  sum(i=0..n-m) sum(j=0..m-1) 1 = (n - m + 1) * m = %d * %d = %d\n", geser, m, geser*m)
	fmt.Fprint(w, "</pre></div>")
	tulisBawah(w)
}
