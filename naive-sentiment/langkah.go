package main

import (
	"fmt"
	"strings"
)

var catatan []string

func langkahIteratif(teks string, pola string) int {
	n := len(teks)
	m := len(pola)
	jumlah := 0

	for i := 0; i <= n-m; i++ {
		j := 0
		for j < m && teks[i+j] == pola[j] {
			catatan = append(catatan, fmt.Sprintf("i=%d j=%d  '%c' == '%c'  cocok, lanjut", i, j, teks[i+j], pola[j]))
			j++
		}
		if j == m {
			catatan = append(catatan, fmt.Sprintf("i=%d  semua huruf cocok -> KETEMU di posisi %d", i, i))
			jumlah++
		} else {
			catatan = append(catatan, fmt.Sprintf("i=%d j=%d  '%c' != '%c'  gagal, geser ke i=%d", i, j, teks[i+j], pola[j], i+1))
		}
	}
	catatan = append(catatan, fmt.Sprintf("selesai, ketemu %d kali", jumlah))
	return jumlah
}

func langkahRekursif(teks string, pola string, i int, j int, kedalaman int) int {
	spasi := strings.Repeat("| ", kedalaman)
	awal := fmt.Sprintf("%snaiveRekursif(i=%d, j=%d)  ", spasi, i, j)

	if i > len(teks)-len(pola) {
		catatan = append(catatan, awal+"i > n-m -> BASE CASE, return 0")
		return 0
	}
	if j < len(pola) && teks[i+j] == pola[j] {
		catatan = append(catatan, awal+fmt.Sprintf("'%c' == '%c' -> REKURSIF CASE 1, lanjut j+1", teks[i+j], pola[j]))
		return langkahRekursif(teks, pola, i, j+1, kedalaman+1)
	}
	jumlah := 0
	if j == len(pola) {
		jumlah = 1
		catatan = append(catatan, awal+"j == m -> KETEMU, REKURSIF CASE 2, return 1 + geser i+1")
	} else {
		catatan = append(catatan, awal+fmt.Sprintf("'%c' != '%c' -> REKURSIF CASE 2, return 0 + geser i+1", teks[i+j], pola[j]))
	}
	return jumlah + langkahRekursif(teks, pola, i+1, 0, kedalaman+1)
}
