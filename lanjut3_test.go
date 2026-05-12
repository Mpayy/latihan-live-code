package latihan_tes

import (
	"fmt"
	"testing"
)

//Soal 1
//Buat function JumlahDigit(n int) int — jumlahkan semua digit dari sebuah angka.
//Input:  1234
//Output: 10  (1+2+3+4)

func JumlahDigit(n int) int {
	total := 0
	for i := n; i > 0; i = i / 10 {
		total = total + (i % 10)

	}
	return total
}

func TestJumlahDigit(t *testing.T) {
	input := 1234
	fmt.Println(JumlahDigit(input))
}

//Soal 2
//Buat function MaksimalSubarray(angka []int) int — cari jumlah subarray berturutan yang paling besar (Kadane's algorithm, tapi boleh brute force).
//Input:  [-2, 1, -3, 4, -1, 2, 1, -5, 4]
//Output: 6  (subarray [4,-1,2,1])

func MaksimalSubarray(angka []int) int {
	currentSum := angka[0]
	maxSum := angka[0]

	for i := 1; i < len(angka); i++ {
		if currentSum+angka[i] < angka[i] {
			currentSum = angka[i]
		} else {
			currentSum = currentSum + angka[i]
		}

		if currentSum > maxSum {
			maxSum = currentSum
		}
	}
	return maxSum
}

func TestJumlahSubarray(t *testing.T) {
	input := []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}
	result := MaksimalSubarray(input)
	fmt.Println(result)
}

//Soal 3
//Buat function BuatSegitiga(n int) — print segitiga bintang setinggi n.
//n=4:
//*
//**
//***
//****

func BuatSegitiga(n int) {
	for i := 1; i <= n; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}

func TestBuatSegitiga(t *testing.T) {
	n := 4
	BuatSegitiga(n)
}

//Soal 4
//Buat function CariDuplikat(angka []int) []int — return angka yang muncul lebih dari sekali, tanpa duplikat di hasil.
//Input:  [1, 2, 3, 2, 4, 3, 5]
//Output: [2, 3]

func CariDuplikat(angka []int) []int {
	clipboard := make(map[int]int)
	var result []int
	for _, a := range angka {
		clipboard[a] = clipboard[a] + 1
	}

	for k, c := range clipboard {
		if c > 1 {
			result = append(result, k)
		}
	}
	return result
}

func TestCariDuplikat(t *testing.T) {
	input := []int{1, 2, 3, 2, 4, 3, 5}
	result := CariDuplikat(input)
	fmt.Println(result)
}

//Soal 5
//Buat function IsPrime(n int) bool — cek apakah bilangan prima.
//2 → true, 7 → true, 9 → false, 1 → false

func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i < n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func TestIsPrime(t *testing.T) {
	input := 7
	result := IsPrime(input)
	fmt.Println(result)
}
