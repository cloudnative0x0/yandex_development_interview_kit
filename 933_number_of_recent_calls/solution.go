package _933_number_of_recent_calls

type RecentCounter struct {
	calls []int
}

func Constructor() RecentCounter {
	return RecentCounter{
		calls: make([]int, 0),
	}
}

func (this *RecentCounter) Ping(t int) int {
	this.calls = append(this.calls, t)

	for this.calls[0] < t-3000 {
		this.calls = this.calls[1:]
	}

	return len(this.calls)
}

//func main() {
//	counter := Constructor()
//	data := []int{1, 100, 3001, 3002}
//
//	for _, t := range data {
//		fmt.Println(counter.Ping(t))
//	}
//}
