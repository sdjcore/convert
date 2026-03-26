package convert_test

import (
	"fmt"

	"github.com/sdjcore/convert"
)

func ExampleValue() {
	// String to int
	i, _ := convert.Value[int]("42")
	fmt.Println(i)

	// Int to string
	s, _ := convert.Value[string](42)
	fmt.Println(s)

	// Bool to string
	bs, _ := convert.Value[string](true)
	fmt.Println(bs)

	// String to bool
	b, _ := convert.Value[bool]("yes")
	fmt.Println(b)

	// Float to int (truncation)
	ti, _ := convert.Value[int](3.9)
	fmt.Println(ti)

	// Output:
	// 42
	// 42
	// true
	// true
	// 3
}

func ExampleSlice() {
	// []int → []float64
	floats, _ := convert.Slice[float64]([]int{1, 2, 3})
	fmt.Println(floats)

	// []int → []string
	strs, _ := convert.Slice[string]([]int{1, 2, 3})
	fmt.Println(strs)

	// []string → []int
	ints, _ := convert.Slice[int]([]string{"10", "20", "30"})
	fmt.Println(ints)

	// Output:
	// [1 2 3]
	// [1 2 3]
	// [10 20 30]
}

func ExampleString() {
	// Scalar to string
	s, _ := convert.String(42)
	fmt.Println(s)

	// Slice to joined string
	j, _ := convert.String([]int{1, 2, 3}, ",")
	fmt.Println(j)

	// Custom separator
	j2, _ := convert.String([]int{1, 2, 3}, " | ")
	fmt.Println(j2)

	// Output:
	// 42
	// 1,2,3
	// 1 | 2 | 3
}

func ExampleFromString() {
	// String to int
	i, _ := convert.FromString[int]("42")
	fmt.Println(i)

	// String to []int
	ints, _ := convert.FromString[[]int]("1,2,3", ",")
	fmt.Println(ints)

	// String to []float64
	floats, _ := convert.FromString[[]float64]("1.5,2.5,3.5", ",")
	fmt.Println(floats)

	// Output:
	// 42
	// [1 2 3]
	// [1.5 2.5 3.5]
}

func ExampleMustValue() {
	v := convert.MustValue[int]("42")
	fmt.Println(v)
	// Output: 42
}
