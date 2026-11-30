package _206_reverse_linked_list

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseList(head *ListNode) *ListNode {
	var prev, cur, next *ListNode
	cur = head

	for cur != nil {
		next = cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}

	return prev
}

//func main() {
//	head := &ListNode{
//		Val: 1,
//		Next: &ListNode{
//			Val: 2,
//			Next: &ListNode{
//				Val:  3,
//				Next: nil,
//			},
//		},
//	}
//
//	reversed := reverseList(head)
//	current := reversed
//	for current != nil {
//		fmt.Printf("%d ", current.Val)
//		current = current.Next
//	}
//	fmt.Println()
//}
