// Written by hand: the two constraints the fixtures use. The rest of the
// stand-in is generated.

package constraints

// Integer is any integer type.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Ordered is any type that supports the ordering operators.
type Ordered interface {
	Integer | ~float32 | ~float64 | ~string
}
