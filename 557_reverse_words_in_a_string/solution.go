package _557_reverse_words_in_a_string

import (
	"slices"
)

func reverseWords(s string) string {
	b := []byte(s)
	left := 0

	for right := 1; right < len(b); right++ {
		if b[right] != ' ' {
			continue
		}

		slices.Reverse(b[left:right])
		left = right + 1
	}

	slices.Reverse(b[left:])

	return string(b)
}

//func main() {
//	fmt.Println(reverseWords("Hello World!"))
//}
