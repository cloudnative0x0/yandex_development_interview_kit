package _125_valid_palindrome

import (
	"strings"
	"unicode"
)

func isPalindrome(s string) bool {
	if len(s) == 0 {
		return true
	}

	arr := strings.ToLower(s)
	left, right := 0, len(arr)-1

	for left < right {
		l := rune(arr[left])
		r := rune(arr[right])

		if !unicode.IsLetter(l) && !unicode.IsDigit(l) {
			left++
		} else if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			right--
		} else if l == r {
			left++
			right--
		} else {
			return false
		}
	}

	return true
}

//func main() {
//	fmt.Println(isPalindrome("race a car"))
//}
