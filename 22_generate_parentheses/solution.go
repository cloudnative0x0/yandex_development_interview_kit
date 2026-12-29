package _22_generate_parentheses

func generateParenthesis(n int) []string {
	if n <= 0 {
		return nil
	}

	buf := make([]byte, 2*n)
	res := make([]string, 0)

	var backtrack func(pos, open, close int)
	backtrack = func(pos, open, close int) {
		if pos == 2*n {
			res = append(res, string(buf))
			return
		}

		if open < n {
			buf[pos] = '('
			backtrack(pos+1, open+1, close)
		}

		if close < open {
			buf[pos] = ')'
			backtrack(pos+1, open, close+1)
		}
	}

	backtrack(0, 0, 0)
	return res
}

//func main() {
//	n := 3
//	fmt.Println(generateParenthesis(n))
//}
