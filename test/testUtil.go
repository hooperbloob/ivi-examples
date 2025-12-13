package test

import (
	"fmt"

	"github.com/gotmc/ivi"
)

type Numeric interface {
	~int | ~int32 | ~int64 |
		~uint | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func TestIDN(unit ivi.Inherent, maker string, model string) {

	fmt.Println("IDN")

	makerGot, err := unit.InstrumentManufacturer()
	if err != nil {

	}

	if makerGot != maker {
		fmt.Printf("❌ Mismatch: expected %v, got %v\n", maker, makerGot)
	} else {
		fmt.Printf("  ✓ OK: %v\n", makerGot)
	}

	modelGot, err := unit.InstrumentModel()
	if err != nil {

	}

	if modelGot != model {
		fmt.Printf("❌ Mismatch: expected %v, got %v\n", model, modelGot)
	} else {
		fmt.Printf("  ✓ OK: %v\n", modelGot)
	}
}

// Setter: receives a context and a numeric value.
type SetterFuncNum[C any, T Numeric] func(context C, value T) error

// Getter: receives a device and returns a numeric value.
type GetterFuncNum[C any, T Numeric] func(context C) (T, error)

func NumericAccessors[C any, T Numeric](
	context C,
	aspectLabel string,
	setter SetterFuncNum[C, T],
	getter GetterFuncNum[C, T],
	values []T,
) {

	fmt.Printf("%s\n", aspectLabel)
	for _, v := range values {
		err := setter(context, v)
		if err != nil {
			fmt.Printf("Error calling setter function")
			return
		}
		got, err := getter(context)

		if got != v {
			fmt.Printf("  ❌ Mismatch: set %v, got %v\n", v, got)
		} else {
			fmt.Printf("  ✓ OK: %v\n", v)
		}
	}
}

// Setter: receives a context and a value.
type SetterFuncAny[C any, T any] func(context C, value T) error

// Getter: receives a device and returns a value.
type GetterFuncAny[C any, T any] func(context C) (T, error)

func EnumAccessors[C any, T any](
	context C,
	aspectLabel string,
	setter SetterFuncAny[C, T],
	getter GetterFuncAny[C, T],
	values []T,
) {

	fmt.Printf("%s\n", aspectLabel)
	for _, v := range values {
		fmt.Printf("  %s", v)
		err := setter(context, v)
		if err != nil {
			fmt.Printf("Error calling setter function")
			return
		}
		got, err := getter(context)

		fmt.Printf(" -> %s\n", got)

		// if got != v {
		// 	fmt.Printf("❌ Mismatch: set %v, got %v\n", v, got)
		// } else {
		// 	fmt.Printf("  ✓ OK: %v\n", v)
		// }
	}
}
