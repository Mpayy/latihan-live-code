package latihan_tes

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

//Soal 1 — String
//Buat function HitungHuruf(kalimat string) map[rune]int yang hitung kemunculan setiap huruf (ignore spasi, case insensitive).
//Input:  "Hello World"
//Output: map[h:1 e:1 l:3 o:2 w:1 r:1 d:1]

func HitungHuruf(kalimat string) map[rune]int {
	kalimat = strings.ToLower(kalimat)
	result := make(map[rune]int)

	for _, r := range kalimat {
		if r == ' ' {
			continue
		}
		result[r]++
	}

	return result
}

func TestHitungHuruf(t *testing.T) {
	input := "Hello World"
	huruf := HitungHuruf(input)

	for k, v := range huruf {
		fmt.Printf("%c: %v\n", k, v)
	}
}

//Soal 2 — Slice
//Buat function PisahGenapGanjil(angka []int) ([]int, []int) — return dua slice, pertama genap, kedua ganjil. Urutan tetap.
//Input:  [1, 2, 3, 4, 5, 6]
//Output: [2, 4, 6], [1, 3, 5]

func PisahGenapGanjil(angka []int) ([]int, []int) {
	var genap []int
	var ganjil []int

	for _, a := range angka {
		if a%2 == 0 {
			genap = append(genap, a)
		} else if a%2 != 0 {
			ganjil = append(ganjil, a)
		}
	}
	return genap, ganjil
}

func TestPisahGenapGanjil(t *testing.T) {
	input := []int{1, 2, 3, 4, 5, 6}
	genap, ganjil := PisahGenapGanjil(input)
	fmt.Println(genap)
	fmt.Println(ganjil)
}

//Soal 3 — Logic
//Buat function FizzBuzz(n int) []string — return slice string dari 1 sampai n:
//
//Kelipatan 3 → "Fizz"
//Kelipatan 5 → "Buzz"
//Kelipatan 3 dan 5 → "FizzBuzz"
//Selain itu → angkanya sebagai string

func FizzBuzz(n int) []string {
	var result []string
	for i := 1; i <= n; i++ {
		if i%3 == 0 && i%5 == 0 {
			result = append(result, "FizzBuzz")
		} else if i%3 == 0 {
			result = append(result, "Fizz")
		} else if i%5 == 0 {
			result = append(result, "Buzz")
		} else {
			result = append(result, strconv.Itoa(i))
		}
	}
	return result
}

func TestFizzBuzz(t *testing.T) {
	result := FizzBuzz(20)
	for _, r := range result {
		fmt.Println(r)
	}
}

//Soal 4 — Struct & Map
//Buat function NilaiTertinggiPerSiswa(nilai []struct{ Nama string; Mapel string; Nilai int }) map[string]int
//yang return nilai tertinggi per siswa dari semua mata pelajaran.
//Input:  [{Budi, Math, 80}, {Budi, IPA, 95}, {Ani, Math, 70}, {Ani, IPA, 75}]
//Output: map[Budi:95 Ani:75]

type NilaiSiswa struct {
	Name  string
	Mapel string
	Nilai int
}

func NilaiTertinggiPerSiswa(nilaiSiswa []NilaiSiswa) map[string]int {
	result := make(map[string]int)
	for _, i := range nilaiSiswa {
		current, ok := result[i.Name]
		if !ok || i.Nilai > current {
			result[i.Name] = i.Nilai
		}
	}
	return result
}

func TestNilaiTertinggiPerSiswa(t *testing.T) {
	input := []NilaiSiswa{
		{
			Name:  "Budi",
			Mapel: "Math",
			Nilai: 80,
		},
		{
			Name:  "Budi",
			Mapel: "IPA",
			Nilai: 95,
		},
		{
			Name:  "Ani",
			Mapel: "Math",
			Nilai: 70,
		},
		{
			Name:  "Ani",
			Mapel: "IPA",
			Nilai: 75,
		},
	}
	result := NilaiTertinggiPerSiswa(input)
	fmt.Println(result)
}
