package _443_string_compression

import "strconv"

func compress(chars []byte) int {
	write := 0
	count := 1

	for read := range chars {
		if read+1 < len(chars) && chars[read] == chars[read+1] {
			count++
			continue
		}

		chars[write] = chars[read]
		write++

		if count > 1 {
			divisor := 1

			for count/divisor >= 10 {
				divisor *= 10
			}

			for divisor > 0 {
				chars[write] = byte(count/divisor) + '0'
				write++

				count %= divisor
				divisor /= 10
			}
		}

		count = 1
	}

	return write
}

func compress2(chars []byte) int {
	count := 1
	write := 0

	for read := range chars {
		if read+1 < len(chars) && chars[read] == chars[read+1] {
			count++
			continue
		}

		chars[write] = chars[read]
		write++

		if count > 1 {
			write += copy(chars[write:], strconv.Itoa(count))
		}

		count = 1
	}

	return write
}

//func main() {
//	chars := []byte{'a', 'a', 'b', 'b', 'b', 'c', 'c', 'c'}
//	fmt.Println(compress(chars))
//}
