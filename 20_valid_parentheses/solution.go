package _20_valid_parentheses

func isValid(s string) bool {
	if len(s)%2 != 0 {
		return false
	}

	stack := make([]byte, 0, len(s))

	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			stack = append(stack, ')')
		case '[':
			stack = append(stack, ']')
		case '{':
			stack = append(stack, '}')
		case '}', ']', ')':
			if len(stack) == 0 || stack[len(stack)-1] != s[i] {
				return false
			}

			stack = stack[:len(stack)-1]
		}
	}

	return len(stack) == 0
}

// The second solution using map as a data structure
// for storing the initial valid parentheses:

//func isValid(s string) bool {
//	if len(s)%2 != 0 {
//		return false
//	}
//
//	var stack []byte
//
//	groups := map[byte]byte{
//		')': '(',
//		']': '[',
//		'}': '{',
//	}
//
//	for i := 0; i < len(s); i++ {
//		char := s[i]
//
//		if char == '(' || char == '[' || char == '{' {
//			stack = append(stack, char)
//			continue
//		}
//
//		if len(stack) > 0 {
//			top := stack[len(stack)-1]
//
//			if top == groups[char] {
//				stack = stack[:len(stack)-1]
//			} else {
//				return false
//			}
//		} else {
//			return false
//		}
//	}
//
//	return len(stack) == 0
//}

// The third solution using if else statements
//func isValid(s string) bool {
//	if len(s)%2 != 0 {
//		return false
//	}
//
//	stack := make([]byte, 0, len(s))
//
//	for i := 0; i < len(s); i++ {
//		char := s[i]
//
//		if char == '(' || char == '[' || char == '{' {
//			stack = append(stack, char)
//		} else {
//			if len(stack) == 0 {
//				return false
//			}
//
//			top := stack[len(stack)-1]
//
//			if char == ')' && top == '(' ||
//				char == ']' && top == '[' ||
//				char == '}' && top == '{' {
//				stack = stack[:len(stack)-1]
//			} else {
//				return false
//			}
//		}
//	}
//
//	return len(stack) == 0
//}

//func main() {
//	fmt.Println(isValid("()"))
//}
