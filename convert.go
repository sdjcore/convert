// Package convert provides a clean, generic API for common type conversions
// across scalars, slices, and strings.
//
// The package is built around four core operations:
//
//   - [Value] converts between scalar types (string, bool, int*, uint*, float*).
//   - [Slice] converts slice elements one-by-one to a new element type.
//   - [String] formats a scalar or slice as a string.
//   - [FromString] parses a string into a scalar or slice type.
//
// Each operation has a Must variant that panics on error instead of returning it.
//
// # Behavioral Rules
//
//   - Numeric → bool: 0 is false, non-zero is true.
//   - Bool → numeric: false is 0, true is 1.
//   - Float → int: truncates toward zero; returns error on overflow, NaN, or Inf.
//   - String parsing: whitespace is trimmed; empty strings return an error for scalars.
//   - Slice string operations: elements are split by separator, trimmed, and empty parts are skipped.
package convert

import (
	"fmt"
	"reflect"
	"strings"
)

// Scalar is a type constraint covering all scalar types supported by this package.
type Scalar interface {
	~string | ~bool |
		~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// String converts a scalar or slice value to its string representation.
//
// For scalar values, it returns the formatted value (e.g., 42 → "42", true → "true").
// For slice values, it formats each element and joins them with the separator.
// The default separator is ",".
//
//	convert.String(42)                   // "42", nil
//	convert.String([]int{1, 2, 3}, ",") // "1,2,3", nil
func String(in any, sep ...string) (string, error) {
	if in == nil {
		return "", newErrTypes("nil", "string", "<nil>",
			"cannot convert nil to string", ErrUnsupported)
	}

	rv := reflect.ValueOf(in)

	if rv.Kind() == reflect.Slice {
		separator := ","
		if len(sep) > 0 {
			separator = sep[0]
		}
		parts := make([]string, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			s, err := scalarToString(rv.Index(i).Interface())
			if err != nil {
				return "", fmt.Errorf("convert.String: element [%d]: %w", i, err)
			}
			parts[i] = s
		}
		return strings.Join(parts, separator), nil
	}

	// Scalar path.
	return scalarToString(in)
}

// MustString is like [String] but panics on error.
func MustString(in any, sep ...string) string {
	s, err := String(in, sep...)
	if err != nil {
		panic(err)
	}
	return s
}

// FromString parses a string into the requested output type.
//
// If OUT is a scalar type, the string is parsed directly.
// If OUT is a slice type (e.g., []int), the string is split by the separator
// (default ","), each part is trimmed and parsed, and empty parts are skipped.
//
//	convert.FromString[int]("42")                    // 42, nil
//	convert.FromString[[]int]("1, 2, 3", ",")        // []int{1, 2, 3}, nil
//	convert.FromString[[]float64]("1.5, 2.5", ",")   // []float64{1.5, 2.5}, nil
func FromString[OUT any](in string, sep ...string) (OUT, error) {
	var zero OUT
	target := reflect.TypeFor[OUT]()

	if target.Kind() == reflect.Slice {
		return fromStringSlice[OUT](in, target, sep...)
	}

	// Scalar path.
	result, err := convertAny(in, target)
	if err != nil {
		return zero, err
	}
	return result.(OUT), nil
}

// MustFromString is like [FromString] but panics on error.
func MustFromString[OUT any](in string, sep ...string) OUT {
	v, err := FromString[OUT](in, sep...)
	if err != nil {
		panic(err)
	}
	return v
}

// fromStringSlice handles the slice branch of FromString.
func fromStringSlice[OUT any](in string, target reflect.Type, sep ...string) (OUT, error) {
	var zero OUT
	separator := ","
	if len(sep) > 0 {
		separator = sep[0]
	}

	elemType := target.Elem()

	// Validate that slice elements are a supported scalar kind.
	if !isSupportedScalarKind(elemType.Kind()) {
		return zero, newErrTypes("string", target.String(), in,
			fmt.Sprintf("unsupported slice element type %s", elemType), ErrUnsupported)
	}

	trimmed := strings.TrimSpace(in)
	if trimmed == "" {
		result := reflect.MakeSlice(target, 0, 0)
		return result.Interface().(OUT), nil
	}

	parts := strings.Split(trimmed, separator)
	result := reflect.MakeSlice(target, 0, len(parts))

	for _, part := range parts {
		p := strings.TrimSpace(part)
		if p == "" {
			continue // skip empty parts
		}
		converted, err := convertAny(p, elemType)
		if err != nil {
			return zero, err
		}
		result = reflect.Append(result, reflect.ValueOf(converted))
	}

	return result.Interface().(OUT), nil
}

// isSupportedScalarKind reports whether the reflect.Kind represents a supported scalar type.
func isSupportedScalarKind(k reflect.Kind) bool {
	switch k {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}
