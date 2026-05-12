package latihan_tes

import (
	"fmt"
	"testing"
)

//Soal 1
//Buat function HilangkanDuplikat(angka []int) []int yang return slice tanpa duplikat, urutan tetap sama.
//Input:  [1, 2, 3, 2, 1, 4]
//Output: [1, 2, 3, 4]

func HilangkanDuplikat(angka []int) []int {
	clipboard := make(map[int]bool)
	var result []int
	for _, i := range angka {
		if !clipboard[i] {
			clipboard[i] = true
			result = append(result, i)
		}
	}
	return result
}

func TestHilangkanDuplikat(t *testing.T) {
	input := []int{
		1, 2, 3, 2, 1, 4,
	}
	result := HilangkanDuplikat(input)
	fmt.Println(result)
}

//Soal 2
//Buat function RotasiKiri(angka []int, k int) []int — geser semua elemen ke kiri sebanyak k posisi.
//Input:  [1, 2, 3, 4, 5], k=2
//Output: [3, 4, 5, 1, 2]

func RotasiKiri(angka []int, k int) []int {
	var result []int
	n := len(angka)
	if n == 0 {
		return angka
	}
	k = k % n
	result = append(result, angka[k:]...)
	result = append(result, angka[:k]...)
	return result
}

func TestRotasiKiri(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}
	k := 2
	fmt.Println(RotasiKiri(input, k))
}

//Soal 3
//Buat function DuaAngkaTerbesar(angka []int) (int, int) — return nilai terbesar pertama dan kedua. Tidak boleh pakai sort.
//Input:  [3, 1, 4, 1, 5, 9, 2, 6]
//Output: 9, 6

func DuaAngkaTerbesar(angka []int) (int, int) {
	terbesarPertama := angka[0]
	terbesarKedua := angka[1]

	if terbesarKedua > terbesarPertama {
		terbesarPertama, terbesarKedua = terbesarKedua, terbesarPertama
	}

	for _, i := range angka[2:] {
		if i > terbesarPertama {
			terbesarKedua = terbesarPertama
			terbesarPertama = i
		} else if i > terbesarKedua {
			terbesarKedua = i
		}
	}

	return terbesarPertama, terbesarKedua
}

func TestDuaAngkaTerbesar(t *testing.T) {
	input := []int{3, 1, 4, 1, 5, 9, 2, 6}
	fmt.Println(DuaAngkaTerbesar(input))
}

//Soal 4
//Buat function GroupByDepartemen(karyawan []Karyawan) map[string][]Karyawan — group slice karyawan berdasarkan departemen. Pakai struct Karyawan dari soal tadi.
//Output: map[
//"engineering": [{...}, {...}],
//"marketing":   [{...}]
//]

func GroupByDepartemen(karyawan []Karyawan) map[string][]Karyawan {
	karyawanMap := make(map[string][]Karyawan)
	for _, i := range karyawan {
		dept := i.Department
		karyawanMap[dept] = append(karyawanMap[dept], i)
	}
	return karyawanMap
}

func TestGroupByDepartemen(t *testing.T) {
	karyawan := []Karyawan{
		{
			Name:       "pai",
			Department: "engineering",
		},
		{
			Name:       "mus",
			Department: "marketing",
		},
		{
			Name:       "indra",
			Department: "engineering",
		},
		{
			Name:       "kayis",
			Department: "finace",
		},
	}

	karyawanMap := GroupByDepartemen(karyawan)
	fmt.Println(karyawanMap)
	fmt.Println(karyawanMap["engineering"])
	fmt.Println(karyawanMap["marketing"])
	fmt.Println(karyawanMap["finace"])
}
