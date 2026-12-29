package _146_lru_cache

import (
	"container/list"
)

type LRUCache struct {
	capacity int
	list     *list.List
	items    map[int]*list.Element
}

type entry struct {
	key int
	val int
}

func Constructor(capacity int) LRUCache {
	return LRUCache{
		capacity: capacity,
		list:     list.New(),
		items:    make(map[int]*list.Element),
	}
}

func (this *LRUCache) Get(key int) int {
	element, ok := this.items[key]
	if !ok {
		return -1
	}

	this.list.MoveToFront(element)

	return element.Value.(entry).val
}

func (this *LRUCache) Put(key, value int) {
	if element, ok := this.items[key]; ok {
		element.Value = entry{key, value}
		this.list.MoveToFront(element)
	} else {
		this.items[key] = this.list.PushFront(entry{key, value})
	}

	if len(this.items) > this.capacity {
		back := this.list.Back()
		if back != nil {
			delete(this.items, back.Value.(entry).key)
			this.list.Remove(back)
		}
	}
}

//func main() {
//	cache := Constructor(2)
//
//	cache.Put(1, 1)
//	cache.Put(2, 2)
//	fmt.Println("Get(1):", cache.Get(1))
//
//	cache.Put(3, 3)
//	fmt.Println("Get(2):", cache.Get(2))
//
//	cache.Put(4, 4)
//	fmt.Println("Get(1):", cache.Get(1))
//	fmt.Println("Get(3):", cache.Get(3))
//	fmt.Println("Get(4):", cache.Get(4))
//}
