package _380_insert_delete_getrandom

import (
	"math/rand/v2"
)

type RandomizeSet struct {
	indexMap map[int]int
	elements []int
}

func Constructor() RandomizeSet {
	return RandomizeSet{
		indexMap: make(map[int]int, 0),
		elements: make([]int, 0),
	}
}

func (this *RandomizeSet) Insert(val int) bool {
	if _, ok := this.indexMap[val]; ok {
		return false
	}

	this.indexMap[val] = len(this.elements)
	this.elements = append(this.elements, val)

	return true
}

func (this *RandomizeSet) Remove(val int) bool {
	idx, ok := this.indexMap[val]
	if !ok {
		return false
	}

	lastIdx := len(this.elements) - 1
	lastVal := this.elements[lastIdx]

	this.elements[idx] = lastVal
	this.indexMap[lastVal] = idx

	this.elements = this.elements[:lastIdx]

	delete(this.indexMap, val)

	return true
}

func (this *RandomizeSet) GetRandom() int {
	randomIndex := rand.IntN(len(this.elements))

	return this.elements[randomIndex]
}

//func main() {
//	rs := Constructor()
//
//	fmt.Println("Insert 1:", rs.Insert(1))
//	fmt.Println("Insert 2:", rs.Insert(2))
//	fmt.Println("Insert 1:", rs.Insert(1))
//
//	fmt.Println("GetRandom:", rs.GetRandom())
//
//	fmt.Println("Remove 1:", rs.Remove(1))
//	fmt.Println("Remove 3:", rs.Remove(3))
//
//	fmt.Println("GetRandom:", rs.GetRandom())
//}
