package main

import "fmt"

func main() {
	// arrays - fixed size, rarely used directly
	var arr [3]int
	arr[0] = 1
	arr[1] = 2
	arr[2] = 3
	fmt.Println("array:", arr)

	// array literal
	arr2 := [3]string{"a", "b", "c"}
	fmt.Println("array2:", arr2)

	// let compiler count
	arr3 := [...]int{1, 2, 3, 4, 5}
	fmt.Println("array3:", arr3, "len:", len(arr3))

	// slices - dynamic, this is what you actually use
	slice := []int{1, 2, 3}
	fmt.Println("slice:", slice)

	// make(type, length, capacity)
	s := make([]int, 3, 5)
	fmt.Println("make slice:", s, "len:", len(s), "cap:", cap(s))

	// append - returns new slice
	s = append(s, 4, 5, 6)
	fmt.Println("after append:", s)

	// slicing - [start:end] end is exclusive
	nums := []int{0, 1, 2, 3, 4, 5}
	fmt.Println("nums[1:4]:", nums[1:4]) // [1 2 3]
	fmt.Println("nums[:3]:", nums[:3])   // [0 1 2]
	fmt.Println("nums[3:]:", nums[3:])   // [3 4 5]

	// slices share underlying array!
	original := []int{1, 2, 3, 4, 5}
	sub := original[1:3]
	sub[0] = 999
	fmt.Println("original:", original) // [1 999 3 4 5] - modified!

	// copy to avoid shared backing array
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copy(dst, src)
	dst[0] = 999
	fmt.Println("src:", src) // unchanged
	fmt.Println("dst:", dst)

	// nil slice
	var nilSlice []int
	fmt.Println("nil slice:", nilSlice, "is nil:", nilSlice == nil)
	// nil slice is safe to append to
	nilSlice = append(nilSlice, 1, 2, 3)
	fmt.Println("after append:", nilSlice)

	// 2d slice
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println("matrix:", matrix)
	fmt.Println("matrix[1][2]:", matrix[1][2])
}
