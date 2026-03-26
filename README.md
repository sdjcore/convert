# convert

A type-safe, generic Go library for converting between scalar types, slices, and strings, with overflow checks, structured errors, and zero dependencies.

```go
i, err := convert.Value[int]("42")          // 42, nil
s, err := convert.Value[string](true)       // "true", nil
f, err := convert.Slice[float64]([]int{1,2}) // []float64{1, 2}, nil
```

## Features

- **Generic API** — leverages Go generics for compile-time type safety
- **Scalar conversions** — `string`, `bool`, `int*`, `uint*`, `float*`, and `uintptr`
- **Slice conversions** — element-wise conversion between any supported scalar types
- **String ↔ anything** — format scalars/slices to strings and parse them back
- **Overflow protection** — range-checked numeric conversions with clear errors
- **Structured errors** — sentinel errors (`ErrOverflow`, `ErrParse`, `ErrUnsupported`) with `errors.Is` / `errors.As` support
- **Zero dependencies** — only the Go standard library

## Installation

```bash
go get github.com/sdjcore/convert
```

Requires **Go 1.21+** (generics + `reflect.TypeFor`).

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/sdjcore/convert"
)

func main() {
    // String → int
    i, _ := convert.Value[int]("42")
    fmt.Println(i) // 42

    // Int → string
    s, _ := convert.Value[string](42)
    fmt.Println(s) // "42"

    // Slice conversion: []int → []string
    strs, _ := convert.Slice[string]([]int{1, 2, 3})
    fmt.Println(strs) // [1 2 3]

    // Join a slice into a string
    joined, _ := convert.String([]int{1, 2, 3}, " | ")
    fmt.Println(joined) // "1 | 2 | 3"

    // Parse a delimited string into a typed slice
    ints, _ := convert.FromString[[]int]("10,20,30", ",")
    fmt.Println(ints) // [10 20 30]
}
```

## API Reference

### `Value[OUT, IN](in IN) (OUT, error)`

Converts a single scalar value from type `IN` to type `OUT`.

```go
v, err := convert.Value[int]("42")        // 42, nil
v, err := convert.Value[float64](42)      // 42.0, nil
v, err := convert.Value[string](true)     // "true", nil
v, err := convert.Value[bool]("yes")      // true, nil
v, err := convert.Value[int](3.9)         // 3, nil  (truncated toward zero)
v, err := convert.Value[int8](200)        // 0, ErrOverflow
```

### `Slice[OUT, IN](in []IN) ([]OUT, error)`

Converts each element of a slice from type `IN` to type `OUT`.

```go
floats, err := convert.Slice[float64]([]int{1, 2, 3})        // []float64{1, 2, 3}
strs, err   := convert.Slice[string]([]int{1, 2, 3})         // []string{"1", "2", "3"}
ints, err   := convert.Slice[int]([]string{"1", "2", "3"})   // []int{1, 2, 3}
bools, err  := convert.Slice[int]([]bool{true, false, true})  // []int{1, 0, 1}
```

On failure, returns a `*SliceError` containing the index of the element that failed:

```go
_, err := convert.Slice[int]([]string{"1", "abc", "3"})
var se *convert.SliceError
if errors.As(err, &se) {
    fmt.Println(se.Index) // 1
}
```

### `String(in any, sep ...string) (string, error)`

Formats a scalar or slice as a string.

```go
s, err := convert.String(42)                     // "42"
s, err := convert.String(3.14)                   // "3.14"
s, err := convert.String(true)                   // "true"
s, err := convert.String([]int{1, 2, 3}, ",")    // "1,2,3"
s, err := convert.String([]int{1, 2, 3}, " | ")  // "1 | 2 | 3"
s, err := convert.String([]int{1, 2, 3})          // "1,2,3"  (default separator: ",")
```

### `FromString[OUT](in string, sep ...string) (OUT, error)`

Parses a string into a scalar or slice type.

```go
i, err := convert.FromString[int]("42")                          // 42
f, err := convert.FromString[float64]("3.14")                    // 3.14
b, err := convert.FromString[bool]("yes")                        // true

// Slice parsing — splits by separator, trims whitespace, skips empty parts
ints, err   := convert.FromString[[]int]("1, 2, 3", ",")        // []int{1, 2, 3}
floats, err := convert.FromString[[]float64]("1.5,2.5", ",")    // []float64{1.5, 2.5}
bools, err  := convert.FromString[[]bool]("true,no,yes", ",")   // []bool{true, false, true}
empty, err  := convert.FromString[[]int]("", ",")               // []int{}
```

### Must Variants

Each function has a `Must` variant that panics instead of returning an error. Useful for package-level initialization or cases where failure is truly unexpected.

| Function | Must Variant |
|---|---|
| `Value[OUT](in)` | `MustValue[OUT](in)` |
| `Slice[OUT](in)` | `MustSlice[OUT](in)` |
| `String(in, sep...)` | `MustString(in, sep...)` |
| `FromString[OUT](in, sep...)` | `MustFromString[OUT](in, sep...)` |

```go
v := convert.MustValue[int]("42")               // 42 — panics if parsing fails
s := convert.MustSlice[string]([]int{1, 2})     // []string{"1", "2"}
```

## Conversion Rules

### Numeric ↔ Numeric

| Conversion | Behavior |
|---|---|
| Widening (e.g. `int8` → `int64`) | Always succeeds |
| Narrowing (e.g. `int64` → `int8`) | Range-checked; returns `ErrOverflow` if out of bounds |
| Signed → unsigned | Rejects negative values with `ErrOverflow` |
| Float → integer | Truncates toward zero; rejects NaN, ±Inf, and overflow |
| Integer → float | Always succeeds (may lose precision for large values) |

### Bool Conversions

| Direction | Rule |
|---|---|
| Numeric → `bool` | `0` → `false`, non-zero → `true` |
| `bool` → numeric | `false` → `0`, `true` → `1` |
| `string` → `bool` | Accepts (case-insensitive): `true/false`, `1/0`, `yes/no`, `on/off` |
| `bool` → `string` | `"true"` or `"false"` |

### String Parsing

- Whitespace is **trimmed** before parsing
- Empty strings return `ErrParse` for scalar types
- For slice parsing: elements are split by separator, each part is trimmed, and **empty parts are skipped**

## Error Handling

All errors are returned as `*ConversionError`, which provides structured context:

```go
type ConversionError struct {
    From   string // source type name (e.g. "string")
    To     string // target type name (e.g. "int8")
    Input  string // string representation of the input value
    Detail string // human-readable explanation
    Err    error  // underlying sentinel error
}
```

### Sentinel Errors

Use `errors.Is` to match error categories:

| Sentinel | Meaning |
|---|---|
| `convert.ErrOverflow` | Value exceeds the target type's range |
| `convert.ErrParse` | String could not be parsed into the target type |
| `convert.ErrUnsupported` | Conversion between the given types is not supported |

```go
_, err := convert.Value[int8](200)
if errors.Is(err, convert.ErrOverflow) {
    fmt.Println("value too large for int8")
}

var ce *convert.ConversionError
if errors.As(err, &ce) {
    fmt.Printf("cannot convert %s(%s) to %s: %s\n", ce.From, ce.Input, ce.To, ce.Detail)
    // "cannot convert int(200) to int8: value 200 overflows int8 (range -128..127)"
}
```

### SliceError

Slice conversion errors include the index of the failing element:

```go
_, err := convert.Slice[int]([]string{"1", "abc", "3"})
var se *convert.SliceError
if errors.As(err, &se) {
    fmt.Printf("element [%d] failed: %v\n", se.Index, se.Err)
}
```

## Supported Types

The `Scalar` type constraint covers:

```
string | bool |
int | int8 | int16 | int32 | int64 |
uint | uint8 | uint16 | uint32 | uint64 | uintptr |
float32 | float64
```

This includes named types based on these underlying types (via the `~` constraint).

## Testing

```bash
go test -v ./...
```

The test suite includes **41 tests** covering:

- Value conversions across all scalar type combinations
- Overflow and range-boundary detection
- Float edge cases (NaN, ±Inf)
- String parse errors
- Slice conversions and error indexing
- `FromString` scalar and slice parsing (with whitespace, empty parts, custom separators)
- Must-variant panic behavior
- `errors.Is` / `errors.As` integration
