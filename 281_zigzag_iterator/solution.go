package _281_zigzag_iterator

//Problem Description
//
// You need to design an iterator that takes two lists of integers and returns their elements
// in an alternating pattern (zigzag order).
//
// The iterator should alternate between the two input vectors, returning one element from the first vector,
// then one from the second vector, then back to the first vector, and so on. When one vector is exhausted,
// the iterator should continue returning elements from the remaining vector.
//
// The ZigzagIterator class needs three methods:
//
// Constructor ZigzagIterator(v1, v2): Initializes the iterator with two integer lists v1 and v2.
//
// hasNext(): Returns true if there are still elements to iterate through from either vector,
// false if both vectors have been completely consumed.
//
// next(): Returns the current element and advances the iterator to prepare for the next element.
//	The elements should be returned in alternating order between the two vectors.
//
// For example, if v1 = [1, 2] and v2 = [3, 4, 5, 6], calling next() repeatedly would return: 1, 3, 2, 4, 5, 6.
//
//The solution uses a circular approach with:
//
// cur: tracks which vector to read from next (0 or 1)
// indexes: maintains the current position in each vector
// vectors: stores references to both input vectors
// The hasNext() method checks if there are remaining elements by cycling through vectors until it finds one with unread
// elements or determines all vectors are exhausted. The next() method retrieves the current element,
// updates the index for that vector, and moves to the next vector in round-robin fashion.

type ZigZagIterator struct {
	vectors [2][]int
	cur     int
}

func NewZigZagIterator(v1, v2 []int) *ZigZagIterator {
	return &ZigZagIterator{vectors: [2][]int{v1, v2}}
}

func (it *ZigZagIterator) HasNext() bool {
	return len(it.vectors[0]) > 0 || len(it.vectors[1]) > 0
}

func (it *ZigZagIterator) Next() int {
	if len(it.vectors[it.cur]) == 0 {
		it.cur = 1 - it.cur
	}

	val := it.vectors[it.cur][0]
	it.vectors[it.cur] = it.vectors[it.cur][1:]
	it.cur = 1 - it.cur

	return val
}

func zigzagIterator(v1 []int, v2 []int) []int {
	it := NewZigZagIterator(v1, v2)
	result := make([]int, 0, len(v1)+len(v2))

	for it.HasNext() {
		result = append(result, it.Next())
	}

	return result
}

//func main() {
//	fmt.Println(zigzagIterator([]int{1, 2}, []int{3, 4, 5, 6})) // [1 3 2 4 5 6]
//	fmt.Println(zigzagIterator([]int{}, []int{1, 2}))           // [1 2]
//	fmt.Println(zigzagIterator([]int{1, 2}, []int{}))           // [1 2]
//	fmt.Println(zigzagIterator([]int{}, []int{}))               // []
//}
