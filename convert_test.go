package convert_test

import (
	"errors"
	"math"
	"testing"

	"github.com/sdjcore/convert"
)

// ---- Value tests ----

func TestValueStringToInt(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"42", 42},
		{"-7", -7},
		{"0", 0},
		{"  99  ", 99}, // whitespace trimmed
	}
	for _, tt := range tests {
		got, err := convert.Value[int](tt.in)
		if err != nil {
			t.Errorf("Value[int](%q) error: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("Value[int](%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestValueIntToString(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{42, "42"},
		{-7, "-7"},
		{0, "0"},
	}
	for _, tt := range tests {
		got, err := convert.Value[string](tt.in)
		if err != nil {
			t.Errorf("Value[string](%d) error: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("Value[string](%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestValueNumericTypes(t *testing.T) {
	// int → float64
	f, err := convert.Value[float64](42)
	if err != nil || f != 42.0 {
		t.Errorf("Value[float64](42) = %v, %v", f, err)
	}

	// float64 → int (truncation)
	i, err := convert.Value[int](3.9)
	if err != nil || i != 3 {
		t.Errorf("Value[int](3.9) = %v, %v; want 3", i, err)
	}

	// negative float → int (truncation toward zero)
	i, err = convert.Value[int](-3.9)
	if err != nil || i != -3 {
		t.Errorf("Value[int](-3.9) = %v, %v; want -3", i, err)
	}

	// int → int8 (within range)
	i8, err := convert.Value[int8](127)
	if err != nil || i8 != 127 {
		t.Errorf("Value[int8](127) = %v, %v", i8, err)
	}

	// uint → int (within range)
	ui, err := convert.Value[int](uint(100))
	if err != nil || ui != 100 {
		t.Errorf("Value[int](uint(100)) = %v, %v", ui, err)
	}

	// int → uint (positive)
	u, err := convert.Value[uint](42)
	if err != nil || u != 42 {
		t.Errorf("Value[uint](42) = %v, %v", u, err)
	}

	// float32 → float64
	f, err = convert.Value[float64](float32(1.5))
	if err != nil || f != float64(float32(1.5)) {
		t.Errorf("Value[float64](float32(1.5)) = %v, %v", f, err)
	}
}

func TestValueBoolConversions(t *testing.T) {
	// bool → string
	s, err := convert.Value[string](true)
	if err != nil || s != "true" {
		t.Errorf("Value[string](true) = %q, %v", s, err)
	}
	s, err = convert.Value[string](false)
	if err != nil || s != "false" {
		t.Errorf("Value[string](false) = %q, %v", s, err)
	}

	// string → bool
	b, err := convert.Value[bool]("true")
	if err != nil || b != true {
		t.Errorf("Value[bool](\"true\") = %v, %v", b, err)
	}
	b, err = convert.Value[bool]("yes")
	if err != nil || b != true {
		t.Errorf("Value[bool](\"yes\") = %v, %v", b, err)
	}
	b, err = convert.Value[bool]("OFF")
	if err != nil || b != false {
		t.Errorf("Value[bool](\"OFF\") = %v, %v", b, err)
	}

	// numeric → bool
	b, err = convert.Value[bool](1)
	if err != nil || b != true {
		t.Errorf("Value[bool](1) = %v, %v", b, err)
	}
	b, err = convert.Value[bool](0)
	if err != nil || b != false {
		t.Errorf("Value[bool](0) = %v, %v", b, err)
	}
	b, err = convert.Value[bool](42)
	if err != nil || b != true {
		t.Errorf("Value[bool](42) = %v, %v", b, err)
	}

	// bool → int
	i, err := convert.Value[int](true)
	if err != nil || i != 1 {
		t.Errorf("Value[int](true) = %v, %v", i, err)
	}
	i, err = convert.Value[int](false)
	if err != nil || i != 0 {
		t.Errorf("Value[int](false) = %v, %v", i, err)
	}

	// bool → float64
	f, err := convert.Value[float64](true)
	if err != nil || f != 1.0 {
		t.Errorf("Value[float64](true) = %v, %v", f, err)
	}
}

func TestValueIdentity(t *testing.T) {
	// Same-type conversions should work.
	s, err := convert.Value[string]("hello")
	if err != nil || s != "hello" {
		t.Errorf("Value[string](\"hello\") = %q, %v", s, err)
	}

	i, err := convert.Value[int](42)
	if err != nil || i != 42 {
		t.Errorf("Value[int](42) = %v, %v", i, err)
	}
}

// ---- Value error tests ----

func TestValueOverflow(t *testing.T) {
	// int → int8 overflow
	_, err := convert.Value[int8](128)
	if err == nil {
		t.Error("Value[int8](128) should error")
	}
	if !errors.Is(err, convert.ErrOverflow) {
		t.Errorf("Value[int8](128) error = %v, want ErrOverflow", err)
	}

	// negative int → uint
	_, err = convert.Value[uint](-1)
	if err == nil {
		t.Error("Value[uint](-1) should error")
	}
	if !errors.Is(err, convert.ErrOverflow) {
		t.Errorf("Value[uint](-1) error = %v, want ErrOverflow", err)
	}
}

func TestValueFloatEdgeCases(t *testing.T) {
	// NaN → int
	_, err := convert.Value[int](math.NaN())
	if err == nil {
		t.Error("Value[int](NaN) should error")
	}

	// +Inf → int
	_, err = convert.Value[int](math.Inf(1))
	if err == nil {
		t.Error("Value[int](+Inf) should error")
	}

	// NaN → uint
	_, err = convert.Value[uint](math.NaN())
	if err == nil {
		t.Error("Value[uint](NaN) should error")
	}

	// Negative float → uint
	_, err = convert.Value[uint](-1.5)
	if err == nil {
		t.Error("Value[uint](-1.5) should error")
	}
}

func TestValueParseErrors(t *testing.T) {
	// Invalid string → int
	_, err := convert.Value[int]("abc")
	if err == nil {
		t.Error("Value[int](\"abc\") should error")
	}
	if !errors.Is(err, convert.ErrParse) {
		t.Errorf("Value[int](\"abc\") error = %v, want ErrParse", err)
	}

	// Empty string → int
	_, err = convert.Value[int]("")
	if err == nil {
		t.Error("Value[int](\"\") should error")
	}

	// Invalid string → bool
	_, err = convert.Value[bool]("maybe")
	if err == nil {
		t.Error("Value[bool](\"maybe\") should error")
	}

	// Empty string → float64
	_, err = convert.Value[float64]("")
	if err == nil {
		t.Error("Value[float64](\"\") should error")
	}
}

// ---- Slice tests ----

func TestSliceIntToFloat64(t *testing.T) {
	got, err := convert.Slice[float64]([]int{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{1, 2, 3}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestSliceIntToString(t *testing.T) {
	got, err := convert.Slice[string]([]int{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"1", "2", "3"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestSliceStringToInt(t *testing.T) {
	got, err := convert.Slice[int]([]string{"1", "2", "3"})
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 2, 3}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestSliceBoolToInt(t *testing.T) {
	got, err := convert.Slice[int]([]bool{true, false, true})
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 0, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestSliceEmpty(t *testing.T) {
	got, err := convert.Slice[string]([]int{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestSliceError(t *testing.T) {
	_, err := convert.Slice[int]([]string{"1", "abc", "3"})
	if err == nil {
		t.Fatal("expected error")
	}
	var se *convert.SliceError
	if !errors.As(err, &se) {
		t.Fatalf("expected SliceError, got %T", err)
	}
	if se.Index != 1 {
		t.Errorf("SliceError.Index = %d, want 1", se.Index)
	}
}

// ---- String tests ----

func TestStringScalar(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{42, "42"},
		{-7, "-7"},
		{3.14, "3.14"},
		{true, "true"},
		{false, "false"},
		{"hello", "hello"},
		{uint(100), "100"},
	}
	for _, tt := range tests {
		got, err := convert.String(tt.in)
		if err != nil {
			t.Errorf("String(%v) error: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("String(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestStringSlice(t *testing.T) {
	got, err := convert.String([]int{1, 2, 3}, ",")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1,2,3" {
		t.Errorf("String([]int{1,2,3}, \",\") = %q, want %q", got, "1,2,3")
	}

	// Custom separator
	got, err = convert.String([]int{1, 2, 3}, " | ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1 | 2 | 3" {
		t.Errorf("got %q, want %q", got, "1 | 2 | 3")
	}

	// Default separator
	got, err = convert.String([]int{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	if got != "1,2,3" {
		t.Errorf("got %q, want %q", got, "1,2,3")
	}
}

func TestStringNil(t *testing.T) {
	_, err := convert.String(nil)
	if err == nil {
		t.Error("String(nil) should error")
	}
}

// ---- FromString tests ----

func TestFromStringScalar(t *testing.T) {
	i, err := convert.FromString[int]("42")
	if err != nil || i != 42 {
		t.Errorf("FromString[int](\"42\") = %v, %v", i, err)
	}

	f, err := convert.FromString[float64]("3.14")
	if err != nil || f != 3.14 {
		t.Errorf("FromString[float64](\"3.14\") = %v, %v", f, err)
	}

	b, err := convert.FromString[bool]("yes")
	if err != nil || b != true {
		t.Errorf("FromString[bool](\"yes\") = %v, %v", b, err)
	}
}

func TestFromStringSlice(t *testing.T) {
	got, err := convert.FromString[[]int]("1,2,3", ",")
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 2, 3}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestFromStringSliceWithWhitespace(t *testing.T) {
	got, err := convert.FromString[[]int]("1 , 2 , 3", ",")
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 2, 3}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestFromStringSliceSkipsEmpty(t *testing.T) {
	got, err := convert.FromString[[]int]("1,,3", ",")
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 3}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestFromStringSliceFloat(t *testing.T) {
	got, err := convert.FromString[[]float64]("1.5,2.5,3.5", ",")
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{1.5, 2.5, 3.5}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestFromStringEmptySlice(t *testing.T) {
	got, err := convert.FromString[[]int]("", ",")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestFromStringSliceBool(t *testing.T) {
	got, err := convert.FromString[[]bool]("true,false,yes,no", ",")
	if err != nil {
		t.Fatal(err)
	}
	want := []bool{true, false, true, false}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

// ---- MustX panic tests ----

func TestMustValuePanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustValue should panic on error")
		}
	}()
	convert.MustValue[int]("not-a-number")
}

func TestMustSlicePanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustSlice should panic on error")
		}
	}()
	convert.MustSlice[int]([]string{"a", "b"})
}

func TestMustStringPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustString should panic on error")
		}
	}()
	convert.MustString(nil)
}

func TestMustFromStringPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustFromString should panic on error")
		}
	}()
	convert.MustFromString[int]("not-a-number")
}

func TestMustValueSuccess(t *testing.T) {
	v := convert.MustValue[int]("42")
	if v != 42 {
		t.Errorf("MustValue[int](\"42\") = %d, want 42", v)
	}
}

func TestMustSliceSuccess(t *testing.T) {
	v := convert.MustSlice[string]([]int{1, 2})
	if v[0] != "1" || v[1] != "2" {
		t.Errorf("MustSlice[string]([]int{1,2}) = %v", v)
	}
}

// ---- ConversionError tests ----

func TestConversionErrorIs(t *testing.T) {
	_, err := convert.Value[int]("abc")
	if !errors.Is(err, convert.ErrParse) {
		t.Errorf("expected ErrParse, got %v", err)
	}

	_, err = convert.Value[int8](200)
	if !errors.Is(err, convert.ErrOverflow) {
		t.Errorf("expected ErrOverflow, got %v", err)
	}
}

func TestConversionErrorAs(t *testing.T) {
	_, err := convert.Value[int]("abc")
	var ce *convert.ConversionError
	if !errors.As(err, &ce) {
		t.Fatalf("expected ConversionError, got %T", err)
	}
	if ce.From == "" || ce.To == "" || ce.Input == "" || ce.Detail == "" {
		t.Errorf("ConversionError fields not populated: %+v", ce)
	}
}

// ---- Edge case: uintptr ----

func TestValueUintptr(t *testing.T) {
	v, err := convert.Value[uintptr](42)
	if err != nil || v != 42 {
		t.Errorf("Value[uintptr](42) = %v, %v", v, err)
	}

	s, err := convert.Value[string](uintptr(255))
	if err != nil || s != "255" {
		t.Errorf("Value[string](uintptr(255)) = %q, %v", s, err)
	}
}

// ---- Cross-type matrix spot checks ----

func TestValueUint8ToInt16(t *testing.T) {
	v, err := convert.Value[int16](uint8(200))
	if err != nil || v != 200 {
		t.Errorf("Value[int16](uint8(200)) = %v, %v", v, err)
	}
}

func TestValueInt64ToUint32Overflow(t *testing.T) {
	_, err := convert.Value[uint32](int64(1 << 33))
	if err == nil {
		t.Error("expected overflow error")
	}
}

func TestValueFloat64ToFloat32(t *testing.T) {
	v, err := convert.Value[float32](1.5)
	if err != nil || v != 1.5 {
		t.Errorf("Value[float32](1.5) = %v, %v", v, err)
	}
}

func TestValueFloat64ToFloat32Overflow(t *testing.T) {
	_, err := convert.Value[float32](math.MaxFloat64)
	if err == nil {
		t.Error("Value[float32](MaxFloat64) should overflow")
	}
}
