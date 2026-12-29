# Tugas Besar Analisis Kompleksitas Algoritma

Website untuk mendeteksi kata sentimen pada judul produk **Amazon Products Dataset 2023** (Kaggle)
dengan algoritma **Naive String Matching** O(n*m), lalu membandingkan kecepatan versi
**iteratif** dan **rekursif**.

## Isi folder
| File | Isi |
|---|---|
| `algoritma.go` | `naiveIteratif`, `naiveRekursif`, `cocokRekursif`, `hitungPerbandingan` |
| `langkah.go` | versi yang mencatat setiap langkah untuk halaman "Langkah demi Langkah" |
| `main.go` | membaca dataset, mengukur waktu, dan halaman website |

## Cara menjalankan
1. Install Go dari https://go.dev/dl/
2. Download dataset dari Kaggle:
   https://www.kaggle.com/datasets/asaniczka/amazon-products-dataset-2023-1-4m-products
   lalu taruh `amazon_products.csv` di folder ini.
   (Kalau file tidak ada, program memakai data contoh.)
3. Buka terminal di folder ini lalu jalankan:
   ```
   go run .
   ```
4. Buka http://localhost:8080 di browser.

Jumlah baris yang dibaca bisa diubah di `main.go` pada `const maksBaris = 100000` (0 = semua).

## Halaman website
- **Beranda**: masukkan kata sentimen positif dan negatif.
- **Hasil**: judul pemenang (misalnya "Iteratif 1.51x lebih cepat"), grafik batang waktu, jumlah kemunculan, jumlah produk, rata-rata rating, jumlah perbandingan huruf,
  dan waktu iteratif vs rekursif.
- **Uji Skalabilitas**: waktu iteratif vs rekursif pada 10%–100% data, dengan grafik garis.
- **Langkah demi Langkah**: perbandingan huruf satu per satu dan isi call stack rekursif.

## Catatan dataset
Dataset ini tidak punya teks ulasan (kolom `reviews` hanya jumlah ulasan),
jadi yang dicari adalah kolom `title` (judul produk). Kolom `stars` dipakai untuk rata-rata rating.

## Kompleksitas
| | Iteratif | Rekursif |
|---|---|---|
| Kasus terburuk | O(n*m) | O(n*m) |
| Kasus terbaik | O(n) | O(n) |
| Memori tambahan | O(1) | O(n+m) (call stack) |

## Penjelasan kode
`PENJELASAN-KODE.html` berisi kamus syntax Go dan penjelasan baris demi baris setiap file.
Buka langsung di browser.
