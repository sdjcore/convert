package convert

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
)

// parseStringToBool parses a string to bool.
// Accepted values (case-insensitive): "true", "false", "1", "0", "yes", "no", "on", "off".
func parseStringToBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "1", "yes", "on":
		return true, nil
	case "false", "0", "no", "off":
		return false, nil
	default:
		return false, errors.New(
			"cannot parse " + strconv.Quote(s) + " as bool: accepted values are true/false, 1/0, yes/no, on/off")
	}
}

// parseStringToInt64 parses a whitespace-trimmed string to int64.
// Returns a wrapped error for empty strings or invalid syntax.
func parseStringToInt64(s string, target reflect.Type) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, newErrTypes("string", target.String(), `""`,
			"cannot parse empty string", ErrParse)
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
			return 0, newErrTypes("string", target.String(), s,
				"value out of range", ErrOverflow)
		}
		return 0, newErrTypes("string", target.String(), s,
			"invalid integer syntax", ErrParse)
	}
	return v, nil
}

// parseStringToUint64 parses a whitespace-trimmed string to uint64.
// Explicitly rejects negative values before parsing.
func parseStringToUint64(s string, target reflect.Type) (uint64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, newErrTypes("string", target.String(), `""`,
			"cannot parse empty string", ErrParse)
	}
	if strings.HasPrefix(s, "-") {
		return 0, newErrTypes("string", target.String(), s,
			"cannot parse negative value as unsigned integer", ErrParse)
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
			return 0, newErrTypes("string", target.String(), s,
				"value out of range", ErrOverflow)
		}
		return 0, newErrTypes("string", target.String(), s,
			"invalid unsigned integer syntax", ErrParse)
	}
	return v, nil
}

// parseStringToFloat64 parses a whitespace-trimmed string to float64.
func parseStringToFloat64(s string, target reflect.Type) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, newErrTypes("string", target.String(), `""`,
			"cannot parse empty string", ErrParse)
	}
	bitSize := 64
	if target.Kind() == reflect.Float32 {
		bitSize = 32
	}
	v, err := strconv.ParseFloat(s, bitSize)
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
			return 0, newErrTypes("string", target.String(), s,
				"value out of range", ErrOverflow)
		}
		return 0, newErrTypes("string", target.String(), s,
			"invalid float syntax", ErrParse)
	}
	return v, nil
}
