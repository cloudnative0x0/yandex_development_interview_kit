package _21_merge_two_sorted_lists

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeTwoLists(list1, list2 *ListNode) *ListNode {
	dummy := &ListNode{}
	curr := dummy

	for list1 != nil && list2 != nil {
		if list1.Val < list2.Val {
			curr.Next = list1
			list1 = list1.Next
		} else {
			curr.Next = list2
			list2 = list2.Next
		}

		curr = curr.Next
	}

	if list1 != nil {
		curr.Next = list1
	} else {
		curr.Next = list2
	}

	return dummy.Next
}

//func main() {
//	list1 := &ListNode{
//		Val: 1,
//		Next: &ListNode{
//			Val:  2,
//			Next: &ListNode{Val: 4},
//		},
//	}
//	list2 := &ListNode{
//		Val: 1,
//		Next: &ListNode{
//			Val:  3,
//			Next: &ListNode{Val: 4},
//		},
//	}
//
//	merged := mergeTwoLists(list1, list2)
//	for node := merged; node != nil; node = node.Next {
//		fmt.Printf("%d -> ", node.Val)
//	}
//	fmt.Println("nil")
//}
//
