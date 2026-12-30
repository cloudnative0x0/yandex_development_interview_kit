package _23_merge_k_sorted_lists

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeKLists(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}

	for len(lists) > 1 {
		merged := merge(lists[0], lists[1])
		lists = append(lists[2:], merged)
	}

	return lists[0]
}

func merge(a, b *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy

	for a != nil && b != nil {
		if b.Val < a.Val {
			a, b = b, a
		}

		tail.Next = a
		tail = a
		a = a.Next
	}

	if a == nil {
		a = b
	}

	tail.Next = a

	return dummy.Next
}

//func main() {
//	lists := []*ListNode{
//		{Val: 1, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5}}},
//		{Val: 1, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4}}},
//		{Val: 2, Next: &ListNode{Val: 6}},
//	}
//
//	for node := mergeKLists(lists); node != nil; node = node.Next {
//		fmt.Print(node.Val, " ")
//	}
//}
