package convert

import (
	"fmt"
	"math"
	"reflect"
)

// intermediateKind classifies the normalized intermediate representation.
type intermediateKind int

const (
	ikInt64 intermediateKind = iota
	ikUint64
	ikFloat64
	ikBool
	ikString
)

// intermediate is a normalized representation of a scalar value.
// Every supported scalar type maps to exactly one intermediate kind.
type intermediate struct {
	kind intermediateKind
	i64  int64
	u64  uint64
	f64  float64
	b    bool
	s    string
}

// normalize converts a concrete scalar value to its intermediate representation.
func normalize(v any) (intermediate, error) {
	switch x := v.(type) {
	case string:
		return intermediate{kind: ikString, s: x}, nil
	case bool:
		return intermediate{kind: ikBool, b: x}, nil
	case int:
		return intermediate{kind: ikInt64, i64: int64(x)}, nil
	case int8:
		return intermediate{kind: ikInt64, i64: int64(x)}, nil
	case int16:
		return intermediate{kind: ikInt64, i64: int64(x)}, nil
	case int32:
		return intermediate{kind: ikInt64, i64: int64(x)}, nil
	case int64:
		return intermediate{kind: ikInt64, i64: x}, nil
	case uint:
		return intermediate{kind: ikUint64, u64: uint64(x)}, nil
	case uint8:
		return intermediate{kind: ikUint64, u64: uint64(x)}, nil
	case uint16:
		return intermediate{kind: ikUint64, u64: uint64(x)}, nil
	case uint32:
		return intermediate{kind: ikUint64, u64: uint64(x)}, nil
	case uint64:
		return intermediate{kind: ikUint64, u64: x}, nil
	case uintptr:
		return intermediate{kind: ikUint64, u64: uint64(x)}, nil
	case float32:
		return intermediate{kind: ikFloat64, f64: float64(x)}, nil
	case float64:
		return intermediate{kind: ikFloat64, f64: x}, nil
	default:
		return intermediate{}, fmt.Errorf("unsupported type: %T", v)
	}
}

// convertAny is the central conversion function. It converts any supported
// scalar value to the type described by target.
func convertAny(in any, target reflect.Type) (any, error) {
	mid, err := normalize(in)
	if err != nil {
		return nil, newErr(in, target, err.Error(), ErrUnsupported)
	}
	return intermediateToTarget(mid, in, target)
}

// intermediateToTarget dispatches the conversion based on the target type's kind.
func intermediateToTarget(mid intermediate, orig any, target reflect.Type) (any, error) {
	switch target.Kind() {
	case reflect.String:
		s, err := formatToString(mid)
		if err != nil {
			return nil, newErr(orig, target, err.Error(), ErrUnsupported)
		}
		v := reflect.New(target).Elem()
		v.SetString(s)
		return v.Interface(), nil

	case reflect.Bool:
		b, err := intermediateToBool(mid)
		if err != nil {
			return nil, newErr(orig, target, err.Error(), ErrParse)
		}
		v := reflect.New(target).Elem()
		v.SetBool(b)
		return v.Interface(), nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i64, err := intermediateToInt64(mid, target)
		if err != nil {
			return nil, err
		}
		if !fitsSignedBits(i64, target.Bits()) {
			return nil, newErr(orig, target,
				fmt.Sprintf("value %d overflows %s (range %d..%d)",
					i64, target, signedMin(target.Bits()), signedMax(target.Bits())),
				ErrOverflow)
		}
		v := reflect.New(target).Elem()
		v.SetInt(i64)
		return v.Interface(), nil

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		u64, err := intermediateToUint64(mid, target)
		if err != nil {
			return nil, err
		}
		if !fitsUnsignedBits(u64, target.Bits()) {
			return nil, newErr(orig, target,
				fmt.Sprintf("value %d overflows %s (max %d)",
					u64, target, unsignedMax(target.Bits())),
				ErrOverflow)
		}
		v := reflect.New(target).Elem()
		v.SetUint(u64)
		return v.Interface(), nil

	case reflect.Float32, reflect.Float64:
		f64, err := intermediateToFloat64(mid, target)
		if err != nil {
			return nil, err
		}
		if target.Kind() == reflect.Float32 {
			if !math.IsNaN(f64) && !math.IsInf(f64, 0) &&
				(f64 > math.MaxFloat32 || f64 < -math.MaxFloat32) {
				return nil, newErr(orig, target,
					fmt.Sprintf("value %g overflows float32", f64), ErrOverflow)
			}
		}
		v := reflect.New(target).Elem()
		v.SetFloat(f64)
		return v.Interface(), nil

	default:
		return nil, newErr(orig, target, "unsupported target type", ErrUnsupported)
	}
}

// --- Intermediate → concrete type converters ---

func intermediateToInt64(mid intermediate, target reflect.Type) (int64, error) {
	switch mid.kind {
	case ikInt64:
		return mid.i64, nil
	case ikUint64:
		if mid.u64 > math.MaxInt64 {
			return 0, newErrTypes("uint64", target.String(),
				fmt.Sprintf("%d", mid.u64), "value exceeds int64 range", ErrOverflow)
		}
		return int64(mid.u64), nil
	case ikFloat64:
		return floatToInt64(mid.f64, target)
	case ikBool:
		if mid.b {
			return 1, nil
		}
		return 0, nil
	case ikString:
		return parseStringToInt64(mid.s, target)
	default:
		return 0, fmt.Errorf("unknown intermediate kind: %d", mid.kind)
	}
}

func intermediateToUint64(mid intermediate, target reflect.Type) (uint64, error) {
	switch mid.kind {
	case ikUint64:
		return mid.u64, nil
	case ikInt64:
		if mid.i64 < 0 {
			return 0, newErrTypes("int64", target.String(),
				fmt.Sprintf("%d", mid.i64), "cannot convert negative value to unsigned type", ErrOverflow)
		}
		return uint64(mid.i64), nil
	case ikFloat64:
		return floatToUint64(mid.f64, target)
	case ikBool:
		if mid.b {
			return 1, nil
		}
		return 0, nil
	case ikString:
		return parseStringToUint64(mid.s, target)
	default:
		return 0, fmt.Errorf("unknown intermediate kind: %d", mid.kind)
	}
}

func intermediateToFloat64(mid intermediate, target reflect.Type) (float64, error) {
	switch mid.kind {
	case ikFloat64:
		return mid.f64, nil
	case ikInt64:
		return float64(mid.i64), nil
	case ikUint64:
		return float64(mid.u64), nil
	case ikBool:
		if mid.b {
			return 1.0, nil
		}
		return 0.0, nil
	case ikString:
		return parseStringToFloat64(mid.s, target)
	default:
		return 0, fmt.Errorf("unknown intermediate kind: %d", mid.kind)
	}
}

func intermediateToBool(mid intermediate) (bool, error) {
	switch mid.kind {
	case ikBool:
		return mid.b, nil
	case ikInt64:
		return mid.i64 != 0, nil
	case ikUint64:
		return mid.u64 != 0, nil
	case ikFloat64:
		return mid.f64 != 0, nil
	case ikString:
		return parseStringToBool(mid.s)
	default:
		return false, fmt.Errorf("unknown intermediate kind: %d", mid.kind)
	}
}

// --- Float → integer helpers ---

const (
	// maxInt64Float is the threshold for int64 overflow when converting from float64.
	// Any float64 >= 2^63 overflows int64.
	maxInt64Float = float64(1 << 63)

	// maxUint64Float is the threshold for uint64 overflow when converting from float64.
	// Any float64 >= 2^64 overflows uint64.
	maxUint64Float = float64(1 << 64)
)

// floatToInt64 truncates a float64 toward zero and validates the result.
func floatToInt64(f float64, target reflect.Type) (int64, error) {
	if math.IsNaN(f) {
		return 0, newErrTypes("float64", target.String(), "NaN",
			"cannot convert NaN to integer", ErrParse)
	}
	if math.IsInf(f, 0) {
		return 0, newErrTypes("float64", target.String(), fmt.Sprintf("%g", f),
			"cannot convert infinity to integer", ErrParse)
	}
	t := math.Trunc(f)
	if t >= maxInt64Float || t < -maxInt64Float {
		return 0, newErrTypes("float64", target.String(), fmt.Sprintf("%g", f),
			"value overflows int64 after truncation", ErrOverflow)
	}
	return int64(t), nil
}

// floatToUint64 truncates a float64 toward zero and validates the result.
func floatToUint64(f float64, target reflect.Type) (uint64, error) {
	if math.IsNaN(f) {
		return 0, newErrTypes("float64", target.String(), "NaN",
			"cannot convert NaN to unsigned integer", ErrParse)
	}
	if math.IsInf(f, 0) {
		return 0, newErrTypes("float64", target.String(), fmt.Sprintf("%g", f),
			"cannot convert infinity to unsigned integer", ErrParse)
	}
	if f < 0 {
		return 0, newErrTypes("float64", target.String(), fmt.Sprintf("%g", f),
			"cannot convert negative float to unsigned type", ErrOverflow)
	}
	t := math.Trunc(f)
	if t >= maxUint64Float {
		return 0, newErrTypes("float64", target.String(), fmt.Sprintf("%g", f),
			"value overflows uint64 after truncation", ErrOverflow)
	}
	return uint64(t), nil
}

// --- Range check helpers ---

func fitsSignedBits(v int64, bits int) bool {
	if bits >= 64 {
		return true
	}
	min := int64(-1) << (bits - 1)
	max := int64(1)<<(bits-1) - 1
	return v >= min && v <= max
}

func fitsUnsignedBits(v uint64, bits int) bool {
	if bits >= 64 {
		return true
	}
	return v <= uint64(1)<<bits-1
}

func signedMin(bits int) int64  { return int64(-1) << (bits - 1) }
func signedMax(bits int) int64  { return int64(1)<<(bits-1) - 1 }
func unsignedMax(bits int) uint64 {
	if bits >= 64 {
		return math.MaxUint64
	}
	return uint64(1)<<bits - 1
}
