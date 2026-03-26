package convert

import "reflect"

// Slice converts each element of the input slice to the requested output element type.
//
// Both IN and OUT must satisfy the [Scalar] constraint.
// Each element is converted individually using the same rules as [Value].
// If any element fails to convert, the error includes the element index.
//
// Example:
//
//	r, err := convert.Slice[float64]([]int{1, 2, 3})       // []float64{1, 2, 3}, nil
//	r, err := convert.Slice[string]([]int{1, 2, 3})        // []string{"1", "2", "3"}, nil
//	r, err := convert.Slice[int]([]string{"1", "2", "3"})  // []int{1, 2, 3}, nil
func Slice[OUT Scalar, IN Scalar](in []IN) ([]OUT, error) {
	target := reflect.TypeFor[OUT]()
	out := make([]OUT, len(in))

	for i, elem := range in {
		result, err := convertAny(any(elem), target)
		if err != nil {
			return nil, &SliceError{Index: i, Err: err}
		}
		out[i] = result.(OUT)
	}
	return out, nil
}

// MustSlice is like [Slice] but panics on error.
func MustSlice[OUT Scalar, IN Scalar](in []IN) []OUT {
	s, err := Slice[OUT](in)
	if err != nil {
		panic(err)
	}
	return s
}

// SliceError wraps a conversion error with the index of the failing element.
type SliceError struct {
	Index int
	Err   error
}

func (e *SliceError) Error() string {
	return "convert.Slice: element [" + itoa(e.Index) + "]: " + e.Err.Error()
}

func (e *SliceError) Unwrap() error {
	return e.Err
}

// itoa is a minimal int-to-string helper to avoid importing strconv in this file.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	buf := [20]byte{}
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
