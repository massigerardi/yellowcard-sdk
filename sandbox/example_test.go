package sandbox_test

import (
	"fmt"

	"github.com/massigerardi/yellowcard-sdk/sandbox"
)

func ExampleSuccessMomoNumber() {
	fmt.Println(sandbox.SuccessMomoNumber("234"))
	// Output: +2341111111111
}

func ExampleFailureMomoNumber() {
	fmt.Println(sandbox.FailureMomoNumber("234"))
	// Output: +2340000000000
}
