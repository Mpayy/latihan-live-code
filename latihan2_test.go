package latihan_tes

import (
	"fmt"
	"testing"
)

//Soal 2 — Struct & Slice (15 menit)
//Buat struct Karyawan dengan field Nama string, Departemen string, Gaji int.
//Buat function FilterByDepartemen(karyawan []Karyawan, dept string) []Karyawan yang return slice karyawan yang departemennya sesuai.
//Lalu buat function RataRataGaji(karyawan []Karyawan) float64.

type Karyawan struct {
	Name       string
	Department string
	Gaji       int
}

func FilterByDepartemen(karyawan []Karyawan, department string) []Karyawan {
	var result []Karyawan
	for _, k := range karyawan {
		if k.Department == department {
			result = append(result, k)
		}
	}
	return result
}

func RataRataGaji(karyawan []Karyawan) float64 {
	var totalGaji float64 = 0
	for _, k := range karyawan {
		totalGaji += float64(k.Gaji)
	}

	rataGaji := totalGaji / float64(len(karyawan))

	return rataGaji
}

func TestKaryawan(t *testing.T) {
	karyawan := []Karyawan{
		{
			Name:       "pai",
			Department: "assyengine",
			Gaji:       10,
		},
		{
			Name:       "mus",
			Department: "welding",
			Gaji:       20,
		},
		{
			Name:       "indra",
			Department: "assyengine",
			Gaji:       30,
		},
		{
			Name:       "fiyan",
			Department: "assyengine",
			Gaji:       40,
		},
		{
			Name:       "fahri",
			Department: "assyengine",
			Gaji:       0,
		},
	}

	fmt.Println(FilterByDepartemen(karyawan, "assyengine"))
	fmt.Println(RataRataGaji(karyawan))
}
