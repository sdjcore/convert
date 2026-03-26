package convert

import (
	"errors"
	"fmt"
	"reflect"
)

// Sentinel errors for use with [errors.Is].
var (
	// ErrUnsupported indicates that a conversion between the given types is not supported.
	ErrUnsupported = errors.New("unsupported conversion")

	// ErrOverflow indicates that the value exceeds the range of the target type.
	ErrOverflow = errors.New("overflow")

	// ErrParse indicates that a string value could not be parsed into the target type.
	ErrParse = errors.New("parse error")
)

// ConversionError provides structured details about a failed conversion.
type ConversionError struct {
	From   string // source type name
	To     string // target type name
	Input  string // string representation of the input value
	Detail string // human-readable explanation
	Err    error  // underlying sentinel error for errors.Is
}

func (e *ConversionError) Error() string {
	return fmt.Sprintf("convert: cannot convert %s(%s) to %s: %s", e.From, e.Input, e.To, e.Detail)
}

func (e *ConversionError) Unwrap() error {
	return e.Err
}

// newErr creates a ConversionError from a concrete input value and reflect.Type target.
func newErr(in any, target reflect.Type, detail string, sentinel error) error {
	return &ConversionError{
		From:   fmt.Sprintf("%T", in),
		To:     target.String(),
		Input:  fmt.Sprintf("%v", in),
		Detail: detail,
		Err:    sentinel,
	}
}

// newErrTypes creates a ConversionError from string type names.
func newErrTypes(fromType, toType, input, detail string, sentinel error) error {
	return &ConversionError{
		From:   fromType,
		To:     toType,
		Input:  input,
		Detail: detail,
		Err:    sentinel,
	}
}
