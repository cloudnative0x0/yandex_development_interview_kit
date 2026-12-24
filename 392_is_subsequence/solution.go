package _392_is_subsequence

func isSubsequence(s string, t string) bool {
	i := 0

	for j := 0; j < len(t) && i < len(s); j++ {
		if s[i] == t[j] {
			i++
		}
	}

	return i == len(s)
}

//func main() {
//	str1, str2 := "abc", "ajnvkbklc"
//	fmt.Println(isSubsequence(str1, str2))
//}
