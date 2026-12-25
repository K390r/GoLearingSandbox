package main

import "fmt"

func symbols(b byte) int {
	switch b {
	case 'I':
		return 1
	case 'V':
		return 5
	case 'X':
		return 10
	case 'L':
		return 50
	case 'C':
		return 100
	case 'D':
		return 500
	case 'M':
		return 1000
	default:
		return 0
	}
}

func romanToInt(s string) int {
	last := 0
	res := 0
	for i := 0; i < len(s); i++ {
		curr := symbols(s[i])
		res += curr
		if last < curr {
			res -= last * 2
		}
		last = curr
	}
	return res
}

func main() {
	fmt.Println(romanToInt("III"))
	fmt.Println(romanToInt("LVIII"))
	fmt.Println(romanToInt("MCMXCIV"))
}
