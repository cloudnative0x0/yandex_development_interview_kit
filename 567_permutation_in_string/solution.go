package _567_permutation_in_string

func checkInclusion(s1, s2 string) bool {
	n1, n2 := len(s1), len(s2)

	if n1 > n2 {
		return false
	}

	var count1, count2 [26]int

	for i := range n1 {
		count1[s1[i]-'a']++
		count2[s2[i]-'a']++
	}

	if count1 == count2 {
		return true
	}

	for i := n1; i < n2; i++ {
		count2[s2[i]-'a']++
		count2[s2[i-n1]-'a']--

		if count1 == count2 {
			return true
		}
	}

	return false
}

//func main() {
//	s1, s2 := "ab", "eidbaooo"
//	fmt.Println(checkInclusion(s1, s2))
//}
