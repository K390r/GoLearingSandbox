package main

import "fmt"

func romanToInt(s string) int {
	symbols := map[byte]int{
		'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000,
	}
	last := 0
	res := 0
	for i := 0; i < len(s); i++ {
		res += symbols[s[i]]
		if last < symbols[s[i]] {
			res -= last * 2
		}
		last = symbols[s[i]]
	}
	return res
}

func main() {
	fmt.Println(romanToInt("III"))
	fmt.Println(romanToInt("LVIII"))
	fmt.Println(romanToInt("MCMXCIV"))
}
