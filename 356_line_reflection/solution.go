package _356_line_reflection

//Problem Description
//
// You are given n points on a 2D plane. Your task is to determine if there exists a vertical line
// (parallel to the y-axis) such that when all points are reflected across this line, the resulting set of points is
// identical to the original set.
//
// A reflection across a vertical line means that for a point (x, y) and a vertical line at position x = c,
// the reflected point would be at (2c - x, y). The y-coordinate remains unchanged while the x-coordinate is
// mirrored across the line.
//
// The problem asks you to return true if such a line of reflection exists, and false otherwise.
//
//Key points to consider:
// The line of reflection must be vertical (parallel to the y-axis)
// After reflection, the set of points must be exactly the same as the original set
// Points can be repeated in the input (duplicates are allowed)
// The reflection line doesn't need to pass through any of the given points
//
//For example:
// Points [(1,1), (3,1)] can be reflected across the line x = 2 to get the same set
// Points [(1,1), (2,2)] cannot be reflected across any vertical line to get the same set
// The solution works by finding the minimum and maximum x-coordinates among all points. If a line of reflection exists,
// it must be at x = (min_x + max_x) / 2. Then it checks if every point (x, y) has its corresponding reflected point
// (min_x + max_x - x, y) in the original set.

func isSymmetric(points [][]int) bool {
	if len(points) == 0 {
		return false
	}

	minX, maxX := points[0][0], points[0][0]
	seen := make(map[[2]int]bool, len(points))

	for _, p := range points {
		x, y := p[0], p[1]
		minX = min(minX, x)
		maxX = max(maxX, x)
		seen[[2]int{x, y}] = true
	}

	sum := minX + maxX

	for _, p := range points {
		if !seen[[2]int{sum - p[0], p[1]}] {
			return false
		}
	}

	return true
}

//func main() {
//	tests := []struct {
//		points [][]int
//		want   bool
//	}{
//		{[][]int{{1, 1}, {3, 1}}, true},
//		{[][]int{{1, 1}, {2, 2}}, false},
//		{[][]int{{1, 1}, {-1, 1}}, true},
//		{[][]int{{1, 1}, {-1, -1}}, false},
//		{[][]int{{1, 1}, {1, 1}, {3, 1}}, true},
//		{[][]int{{0, 0}, {1, 0}, {3, 0}}, false},
//		{[][]int{}, true},
//	}
//
//	for _, t := range tests {
//		got := isSymmetric(t.points)
//		fmt.Println(t.points, "get:", got, "expected:", t.want, "ok:", got == t.want)
//	}
//}
