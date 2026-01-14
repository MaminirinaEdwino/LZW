package main

import (
	"fmt"
	"slices"
	"strings"
)

type EncodedChar struct {
	Dictionnaire string
	Encodage     int
}

func GetAllChar(data string) []string {
	var res []string
	for _, i := range strings.Split(data, "") {
		if !slices.Contains(res, i) {
			res = append(res, i)
		}
	}
	return res
}

func CheckIfContainsChar(data []EncodedChar, char string) bool {
	for _, i := range data {
		if i.Dictionnaire == char {
			return true
		}
	}

	return false
}

func GetEncodage(data []EncodedChar, char string) int {
	for i, content := range data {
		if content.Dictionnaire == char {
			return i
		}
	}
	return 0
}

func Encode(data string) ([]string, []int) {
	var result []EncodedChar
	var char string
	var compressedData []string
	var compressedDataPart2 []int
	for _, i := range GetAllChar(data) {
		result = append(result, EncodedChar{
			Dictionnaire: i,
			Encodage:     -1,
		})
	}
	cursor := 0
	char = strings.Split(data, "")[cursor]
	for cursor < len(data) {
		if CheckIfContainsChar(result, char) {
			cursor++
			if cursor < len(data) {
				char += strings.Split(data, "")[cursor]
			}
		} else {
			result = append(result, EncodedChar{
				Dictionnaire: char,
				Encodage:     GetEncodage(result, char[:len(char)-1]),
			})
			char = strings.Split(data, "")[cursor]
		}
	}
	fmt.Println(string(result[len(result)-1].Dictionnaire))
	fmt.Println(result)
	// [len(result[len(result)-1].Dictionnaire)-1]
	// if CheckIfContainsChar(result, result[len(result)-1].Dictionnaire[:len(result[len(result)-1].Dictionnaire)-1]) {
	// 	enc1 := GetEncodage(result, result[len(result)-1].Dictionnaire[len(result[len(result)-1].Dictionnaire)-1:])
	// 	enc2 := GetEncodage(result, result[len(result)-1].Dictionnaire[:len(result[len(result)-1].Dictionnaire)-1])
	// 	result = append(result, EncodedChar{
	// 		Encodage: enc1,
	// 	})
	// 	result = append(result, EncodedChar{
	// 		Encodage: enc2,
	// 	})
	// } else {
	// 	result = append(result, EncodedChar{
	// 		Encodage: GetEncodage(result, result[len(result)-1].Dictionnaire[len(result[len(result)-1].Dictionnaire)-1:]),
	// 	})
	// }
	result = append(result, EncodedChar{
		Encodage: GetEncodage(result, result[len(result)-1].Dictionnaire[len(result[len(result)-1].Dictionnaire)-1:]),
	})

	for _, i := range result {
		if i.Encodage < 0 {
			compressedData = append(compressedData, i.Dictionnaire)
		}
	}
	// compressedData = append(compressedData, "dico")
	for _, i := range result {
		if i.Encodage >= 0 {
			compressedDataPart2 = append(compressedDataPart2, i.Encodage)
		}
	}
	fmt.Println(compressedData, compressedDataPart2)
	// fmt.Println(compressedData)
	return compressedData, compressedDataPart2
}

func Decode(data []string, dataInt []int) {
	var Decodage []string
	// dico := strings.Split(data, "|dico|")[0]
	// encoded := strings.Split(data, "|dico|")[1]

	// fmt.Println(dico, encoded)
	Dictionnaire := data

	for range len(Dictionnaire) {
		Decodage = append(Decodage, "")
	}
	for _, value := range dataInt {
		val := value
		Decodage = append(Decodage, Dictionnaire[val])
		Dictionnaire = append(Dictionnaire, Dictionnaire[val])
		if Decodage[len(Decodage)-2] != "" {
			Dictionnaire[len(Decodage)-2] += Decodage[len(Decodage)-1][:1]
		}
	}
	fmt.Println(strings.Join(Decodage, ""))
}

func main() {
	fmt.Println("LZW")
	// Decode(Encode("ABABBABCABABBA")) // [A B C] [0 1 3 4 1 2 3 5 0]
	// Decode(Encode("CABRACADABRARRARRAD")) // [C A B R D] [0 1 2 3 1 5 4 6 8 3 13 8 4]
	Decode(Encode("TESTE MICRO TECHNIQUE MICO CHI GAGAGOSE CAFARD DE MOZAMBIQUE")) // [C A B R D] [0 1 2 3 1 5 4 6 8 3 13 8 4]
	// Decode(Encode("ABCDEABCDFABCDEABCDEABCDFABCABABAABA")) // [A B C D E F] [0 1 2 3 4 6 8 5 11 9 14 10 7 3 13 7 6 22 0 22]
}
