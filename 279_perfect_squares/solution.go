package _279_perfect_squares

import (
	"math"
)

func numSquares(n int) int {
	m := n

	for m%4 == 0 {
		m /= 4
	}

	if m%8 == 7 {
		return 4
	}

	for i := 0; i*i <= n; i++ {
		j := int(math.Sqrt(float64(n - i*i)))
		if i*i+j*j == n {
			if i == 0 {
				return 1
			}
			return 2
		}
	}

	return 3
}

//func main() {
//	tests := []struct {
//		n, want int
//	}{
//		{1, 1},
//		{12, 3}, // 4 + 4 + 4
//		{13, 2}, // 4 + 9
//		{7, 4},  // 4 + 1 + 1 + 1
//		{28, 4}, // 25 + 1 + 1 + 1
//		{100, 1},
//	}
//
//	for _, tc := range tests {
//		got := numSquares(tc.n)
//		fmt.Printf("n=%d got=%d want=%d\n", tc.n, got, tc.want)
//	}
//}
