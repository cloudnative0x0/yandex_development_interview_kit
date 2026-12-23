package _234_palindrome_linked_list

type ListNode struct {
	Val  int
	Next *ListNode
}

func isPalindrome(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return true
	}

	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	var prev *ListNode = nil

	curr := slow
	for curr != nil {
		nextTemp := curr.Next
		curr.Next = prev
		prev = curr
		curr = nextTemp
	}

	left, right := head, prev
	for right != nil {
		if left.Val != right.Val {
			return false
		}

		left = left.Next
		right = right.Next
	}

	return true
}

//func buildList(vals []int) *ListNode {
//	if len(vals) == 0 {
//		return nil
//	}
//
//	head := &ListNode{Val: vals[0]}
//	curr := head
//
//	for _, v := range vals[1:] {
//		curr.Next = &ListNode{Val: v}
//		curr = curr.Next
//	}
//
//	return head
//}
//
//func main() {
//	tests := [][]int{
//		{1, 2, 2, 1},
//		{1, 2, 3, 2, 1},
//		{1, 2},
//		{1},
//		{},
//	}
//
//	for _, vals := range tests {
//		head := buildList(vals)
//		fmt.Printf("%v -> %v\n", vals, isPalindrome(head))
//	}
//}
