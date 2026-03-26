package convert

import "reflect"

// Value converts a scalar input of type IN to a scalar output of type OUT.
//
// Both IN and OUT must satisfy the [Scalar] constraint (string, bool, int*, uint*, float*).
// The conversion follows these rules:
//
//   - Numeric types: range-checked, with error on overflow.
//   - Float → int: truncates toward zero.
//   - Bool → numeric: false=0, true=1.
//   - Numeric → bool: 0=false, non-zero=true.
//   - String → numeric/bool: parsed with whitespace trimming.
//   - Any → string: formatted using strconv.
//
// Example:
//
//	v, err := convert.Value[int]("42")     // 42, nil
//	v, err := convert.Value[float64](42)   // 42.0, nil
//	v, err := convert.Value[string](true)  // "true", nil
func Value[OUT Scalar, IN Scalar](in IN) (OUT, error) {
	var zero OUT
	target := reflect.TypeFor[OUT]()

	result, err := convertAny(any(in), target)
	if err != nil {
		return zero, err
	}
	return result.(OUT), nil
}

// MustValue is like [Value] but panics on error.
func MustValue[OUT Scalar, IN Scalar](in IN) OUT {
	v, err := Value[OUT](in)
	if err != nil {
		panic(err)
	}
	return v
}
