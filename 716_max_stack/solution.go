package _716_max_stack

//Design a stack data structure that supports standard stack
//operations and allows retrieving and removing its maximum value.
//
//Implement the MaxStack class with the following methods:
//
//- MaxStack() — Creates an empty stack.
//
//- void push(int x) — Adds x to the top of the stack.
//
//- int pop() — Removes and returns the top element.
//
//- int top() — Returns the top element without modifying the stack.
//
//- int peekMax() — Returns the largest value currently stored
//in the stack without removing it.
//
//- int popMax() — Removes and returns the largest value in
//the stack. If multiple elements have the same maximum value,
//remove only the one closest to the top.
//
//Your implementation must achieve O(1) time complexity for top()
//and O(log n) or better for all remaining operations.
//
//
//Example 1:
//
//Input
//["MaxStack","push","push","push","top","popMax","top","peekMax","pop","top"]
//[[],[5],[1],[5],[],[],[],[],[],[]]
//
//Output
//[null,null,null,null,5,5,1,5,1,5]
//
//Explanation
//
//MaxStack stk = new MaxStack();
//
//stk.push(5);   // [5]
//stk.push(1);   // [5, 1]
//stk.push(5);   // [5, 1, 5]
//stk.top();     // returns 5, stack = [5, 1, 5]
//stk.popMax();  // returns 5, stack = [5, 1]
//stk.top();     // returns 1, stack = [5, 1]
//stk.peekMax(); // returns 5, stack = [5, 1]
//stk.pop();     // returns 1, stack = [5]
//stk.top();     // returns 5, stack = [5]
//
//
//Constraints:
//
//- -10^7 <= x <= 10^7
//- The total number of calls to push, pop, top, peekMax
//and popMax will not exceed 10^5.
//- The stack is guaranteed to be non-empty whenever
//pop, top, peekMax or popMax is invoked.

type Node struct {
	value int
	id    int
	index int
	prev  *Node
	next  *Node
}

type MaxHeap []*Node

func (h MaxHeap) Len() int {
	return len(h)
}

func (h MaxHeap) Less(i, j int) bool {
	if h[i].value == h[j].value {
		return h[i].id > h[j].id
	}

	return h[i].value > h[j].value
}

func (h MaxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]

	h[i].index = i
	h[j].index = j
}

func (h *MaxHeap) Push(x any) {
	node := x.(*Node)

	node.index = len(*h)
	*h = append(*h, node)
}

func (h *MaxHeap) Pop() any {
	old := *h
	n := len(old)

	node := old[n-1]
	old[n-1] = nil
	node.index = -1

	*h = old[:n-1]

	return node
}

//func main() {
//	h := &MaxHeap{}
//	heap.Init(h)
//
//	values := []int{5, 1, 8, 3, 2, 8}
//
//	for id, value := range values {
//		heap.Push(h, &Node{
//			value: value,
//			id:    id,
//		})
//	}
//
//	fmt.Println("Max Heap:")
//	for _, node := range *h {
//		fmt.Printf("value: %d, id: %d, index: %d\n",
//			node.value, node.id, node.index)
//	}
//	fmt.Println("Max:", (*h)[0].value)
//
//	fmt.Println("Pop:")
//	for h.Len() > 0 {
//		node := heap.Pop(h).(*Node)
//
//		fmt.Printf("value: %d, id: %d\n",
//			node.value, node.id)
//	}
//}
