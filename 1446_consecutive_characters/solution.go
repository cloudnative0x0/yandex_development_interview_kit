package _1446_consecutive_characters

func maxPower(s string) int {
	curr, best := 1, 1

	for i := 1; i < len(s); i++ {
		if s[i] == s[i-1] {
			curr++
		} else {
			curr = 1
		}

		best = max(best, curr)
	}

	return best
}

//func main() {
//	fmt.Println(maxPower("leetcode"))
//}
