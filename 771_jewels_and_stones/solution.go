package main

func numJewelsInStones(jewels string, stones string) int {
	var mask uint64
	count := 0

	for i := 0; i < len(jewels); i++ {
		mask |= 1 << (jewels[i] - 'A')
	}

	for i := 0; i < len(stones); i++ {
		if mask&(1<<(stones[i]-'A')) != 0 {
			count++
		}
	}

	return count
}

//func main() {
//	jewels := "aA"
//	stones := "aAAbbbbbbb"
//	fmt.Println(numJewelsInStones(jewels, stones))
//}
