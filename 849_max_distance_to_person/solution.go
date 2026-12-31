package _849_max_distance_to_person

func maxDistToClosest(seats []int) int {
	best, prev := 0, -1

	for i, seat := range seats {
		if seat != 1 {
			continue
		}

		if prev == -1 {
			best = i
		} else {
			best = max(best, (i-prev)/2)
		}

		prev = i
	}

	return max(best, len(seats)-1-prev)
}

//func main() {
//	tests := []struct {
//		seats []int
//		want  int
//	}{
//		{[]int{1, 0, 0, 0, 1, 0, 1}, 2}, // середина промежутка
//		{[]int{1, 0, 0, 0}, 3},          // пустые места в конце
//		{[]int{0, 0, 0, 1}, 3},          // пустые места в начале
//		{[]int{0, 1}, 1},
//		{[]int{1, 0, 0, 1}, 1}, // чётный промежуток
//	}
//
//	for _, tc := range tests {
//		got := maxDistToClosest(tc.seats)
//		fmt.Printf("seats=%v got=%d want=%d\n", tc.seats, got, tc.want)
//	}
//}
