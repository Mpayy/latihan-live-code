package latihan_tes

import (
	"fmt"
	"strings"
	"testing"
)

//Soal 1 — Slice
//Buat function CariAngkaMissing(angka []int, n int) []int — dari angka 1 sampai n, cari yang tidak ada di slice.
//Input:  [1, 2, 4, 6], n=6
//Output: [3, 5]

func CariAngkaMissing(angka []int, n int) []int {
	clipboard := make(map[int]bool)
	var result []int

	for _, i := range angka {
		clipboard[i] = true
	}
	fmt.Println(clipboard)

	for i := 1; i < n; i++ {
		if !clipboard[i] {
			result = append(result, i)
		}
	}

	return result
}

func TestCariAngkaMissing(t *testing.T) {
	input := []int{1, 2, 4, 6}
	n := 6
	missing := CariAngkaMissing(input, n)
	fmt.Println(missing)
}

//Soal 2 — String
//Buat function BalikKataPerKata(kalimat string) string — balik urutan katanya, bukan hurufnya.
//Input:  "saya suka golang"
//Output: "golang suka saya"

func BalikKataPerKata(kalimat string) string {
	split := strings.Split(kalimat, " ")
	fmt.Println(split)
	kiri := 0
	kanan := len(split) - 1

	for kiri < kanan {
		split[kiri], split[kanan] = split[kanan], split[kiri]
		kiri++
		kanan--
	}
	fmt.Println(split)
	balikKata := strings.Join(split, " ")
	return balikKata
}

func TestBalikKataPerKata(t *testing.T) {
	input := "saya suka golang"
	result := BalikKataPerKata(input)
	fmt.Println(result)
}

//Soal 3 — Struct & Logic
//Buat function SiswaLulus(siswa []struct{ Nama string; Nilai int }, minLulus int) ([]string, []string) — return dua slice: pertama nama yang lulus, kedua yang tidak lulus.
//Input:  [{Budi,80},{Ani,55},{Cici,75},{Dodi,40}], minLulus=60
//Output: ["Budi","Cici"], ["Ani","Dodi"]

func SiswaLulus(siswa []struct {
	Nama  string
	Nilai int
}, minLulus int) ([]string, []string) {
	var lulus []string
	var tidakLulus []string

	for _, s := range siswa {
		if s.Nilai > minLulus {
			lulus = append(lulus, s.Nama)
		} else if s.Nilai < minLulus {
			tidakLulus = append(tidakLulus, s.Nama)
		}
	}
	return lulus, tidakLulus
}

func TestSiswaLulus(t *testing.T) {
	siswa := []struct {
		Nama  string
		Nilai int
	}{
		{
			Nama:  "Budi",
			Nilai: 80,
		},
		{
			Nama:  "Ani",
			Nilai: 55,
		},
		{
			Nama:  "Cici",
			Nilai: 75,
		},
		{
			Nama:  "Dodi",
			Nilai: 40,
		},
	}

	minLulus := 60

	lulus, tidakLulus := SiswaLulus(siswa, minLulus)
	fmt.Println(lulus)
	fmt.Println(tidakLulus)
}

//Soal 4 — Logic
//Buat function IsAnagram(a, b string) bool — cek apakah dua kata adalah anagram (huruf sama, urutan beda), case insensitive.
//"listen", "silent" → true
//"hello",  "world"  → false

func IsAnagram(a, b string) bool {
	a = strings.ToLower(a)
	b = strings.ToLower(b)

	if len([]rune(a)) != len([]rune(b)) {
		return false
	}

	clipboard := make(map[rune]int)

	for _, i := range a {
		clipboard[i]++
	}

	for _, i := range b {
		clipboard[i]--
	}

	for _, v := range clipboard {
		if v != 0 {
			return false
		}
	}
	return true
}

func TestIsAnagram(t *testing.T) {
	a := "listen"
	b := "silent"
	fmt.Println(IsAnagram(a, b))
}
