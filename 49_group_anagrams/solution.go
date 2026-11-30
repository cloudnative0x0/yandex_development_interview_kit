package _49_group_anagrams

import (
	"slices"
)

func groupAnagrams(strs []string) [][]string {
	if len(strs) <= 1 {
		return [][]string{strs}
	}

	groups := make(map[string][]string, 0)

	for _, str := range strs {
		sortedStr := sortStr(str)
		groups[sortedStr] = append(groups[sortedStr], str)
	}

	result := make([][]string, 0)

	for _, group := range groups {
		result = append(result, group)
	}

	return result
}

func sortStr(str string) string {
	b := []byte(str)
	slices.Sort(b)

	return string(b)
}

//func main() {
//	fmt.Println(groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"}))
//}
