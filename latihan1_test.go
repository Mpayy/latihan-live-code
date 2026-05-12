package latihan_tes

import (
	"fmt"
	"testing"
)

//Soal 1 — Logika Dasar (10 menit)
//Buat function CekPalindrom(kata string) bool yang return true kalau kata tersebut palindrom.
//"kasur rusak" → true
//"golang"      → false
//"radar"       → true
//Hint yang boleh kamu pakai: strings.ToLower, loop biasa.

func CekPalindrom(kata string) bool {
	runes := []rune(kata)
	//kiri := 0
	//kanan := len(runes) - 1
	//
	//for kiri < kanan {
	//	if runes[kiri] != runes[kanan] {
	//		return false
	//	}
	//	kiri++
	//	kanan--
	//}
	//
	//return true

	for i := 0; i < len(runes)/2; i++ {
		if runes[i] != runes[len(runes)-1-i] {
			return false
		}
	}
	return true
}

func TestCekPalindrom(t *testing.T) {
	kata := "radar"
	fmt.Println(CekPalindrom(kata))
}
