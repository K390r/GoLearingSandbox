package main

import "fmt"

func groupAnagrams(strs []string) [][]string {
	patterns := make(map[[26]int][]string)

	for _, s := range strs {
		var count [26]int
		for i := 0; i < len(s); i++ {
			count[s[i]-'a']++
		}
		patterns[count] = append(patterns[count], s)
	}

	res := make([][]string, 0, len(patterns))
	for _, group := range patterns {
		res = append(res, group)
	}
	return res
}

func main() {
	strs := []string{"eat", "tea", "tan", "ate", "nat", "bat"}
	fmt.Println(groupAnagrams(strs))
}
