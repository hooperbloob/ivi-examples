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

	makerGot, _ := unit.InstrumentManufacturer()

	if makerGot != maker {
		fmt.Printf("  ❌ Mismatch: expected %v, got %v\n", maker, makerGot)
	} else {
		fmt.Printf("  ✓ Manufacturer: %v\n", makerGot)
	}

	modelGot, _ := unit.InstrumentModel()

	if modelGot != model {
		fmt.Printf("  ❌ Mismatch: expected %v, got %v\n", model, modelGot)
	} else {
		fmt.Printf("  ✓ Model: %v\n", modelGot)
	}

	serialGot, _ := unit.InstrumentSerialNumber()
	fmt.Printf("  ✓ Serial#: %v\n", serialGot)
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
			continue
		}
		got, err := getter(context)
		if err != nil {
			fmt.Printf("  %s\n", err.Error())
			continue
		}

		if got != v {
			fmt.Printf("  ❌ Mismatch: set %v, got %v\n", v, got)
		} else {
			fmt.Printf("  ✓ OK: %v\n", v)
		}

	}
}
