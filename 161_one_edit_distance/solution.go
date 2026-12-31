package _161_one_edit_distance

//Given two strings s and t, determine if they are both one edit distance apart.
//
//Note:
//
//There are 3 possiblities to satisify one edit distance apart:
//
//Insert a character into s to get t
//Delete a character from s to get t
//Replace a character of s to get t
//Example 1:
//
//Input: s = "ab", t = "acb"
//Output: true
//Explanation: We can insert 'c' into s to get t.
//
//Example 2:
//
//Input: s = "cab", t = "ad"
//Output: false
//Explanation: We cannot get t from s by only one step.
//Example 3:
//
//Input: s = "1203", t = "1213"
//Output: true
//Explanation: We can replace '0' with '1' to get t.

func isOneEditDistance(s, t string) bool {
	if len(s) > len(t) {
		s, t = t, s
	}

	if len(t)-len(s) > 1 {
		return false
	}

	for i := 0; i < len(s); i++ {
		if s[i] != t[i] {
			if len(s) == len(t) {
				return s[i+1:] == t[i+1:]
			}

			return s[i:] == t[i+1:]
		}
	}

	return len(t) == len(s)+1
}

//func main() {
//	tests := []struct {
//		s, t string
//		want bool
//	}{
//		{"ab", "acb", true},    // вставка
//		{"cab", "ad", false},   // нужно больше одной правки
//		{"1203", "1213", true}, // замена
//		{"abc", "ab", true},    // удаление
//		{"abc", "abc", false},  // строки одинаковы
//		{"", "a", true},
//		{"", "", false},
//	}
//
//	for _, tc := range tests {
//		got := isOneEditDistance(tc.s, tc.t)
//		fmt.Printf("s=%q t=%q got=%v want=%v\n", tc.s, tc.t, got, tc.want)
//	}
//}
