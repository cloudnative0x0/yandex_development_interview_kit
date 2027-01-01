package _763_partition_labels

func partitionLabels(s string) []int {
	var last [26]int
	for i := 0; i < len(s); i++ {
		last[s[i]-'a'] = i
	}

	res := []int{}
	start, end := 0, 0
	for i := 0; i < len(s); i++ {
		end = max(end, last[s[i]-'a'])

		if i == end {
			res = append(res, end-start+1)
			start = i + 1
		}
	}

	return res
}

//func main() {
//	fmt.Println(partitionLabels("ababcbacadefegdehijhklij")) // [9 7 8]
//}
