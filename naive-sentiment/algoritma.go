package main

func naiveIteratif(teks string, pola string) int {
	n := len(teks)
	m := len(pola)
	jumlah := 0

	for i := 0; i <= n-m; i++ {
		j := 0
		for j < m && teks[i+j] == pola[j] {
			j++
		}
		if j == m {
			jumlah++
		}
	}
	return jumlah
}

func naiveRekursif(teks string, pola string, i int, j int) int {
	if i > len(teks)-len(pola) {
		return 0
	}
	if j < len(pola) && teks[i+j] == pola[j] {
		return naiveRekursif(teks, pola, i, j+1)
	}
	jumlah := 0
	if j == len(pola) {
		jumlah = 1
	}
	return jumlah + naiveRekursif(teks, pola, i+1, 0)
}

func hitungPerbandingan(teks string, pola string) int {
	n := len(teks)
	m := len(pola)
	banyak := 0

	for i := 0; i <= n-m; i++ {
		for j := 0; j < m; j++ {
			banyak++
			if teks[i+j] != pola[j] {
				break
			}
		}
	}
	return banyak
}
