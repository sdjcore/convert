package convert

import (
	"fmt"
	"strconv"
)

// scalarToString converts a scalar value (passed as any) to its string representation.
func scalarToString(v any) (string, error) {
	mid, err := normalize(v)
	if err != nil {
		return "", fmt.Errorf("cannot format %T as string: %w", v, err)
	}
	return formatToString(mid)
}

// formatToString converts an intermediate value to its string representation.
func formatToString(mid intermediate) (string, error) {
	switch mid.kind {
	case ikString:
		return mid.s, nil
	case ikBool:
		return strconv.FormatBool(mid.b), nil
	case ikInt64:
		return strconv.FormatInt(mid.i64, 10), nil
	case ikUint64:
		return strconv.FormatUint(mid.u64, 10), nil
	case ikFloat64:
		return strconv.FormatFloat(mid.f64, 'f', -1, 64), nil
	default:
		return "", fmt.Errorf("unknown intermediate kind: %d", mid.kind)
	}
}
