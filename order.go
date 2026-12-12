// Licensed under the MIT license, see LICENSE file for details.

package qt

import "errors"

// Before returns a Checker checking that got.Before(want) is true.
// It works with time.Time and other types with a Before method.
func Before[T interface{ Before(T) bool }](got, want T) Checker {
	return &orderChecker[T]{argPairOf(got, want), T.Before, "got is not before want"}
}

// After returns a Checker checking that got.After(want) is true.
// It works with time.Time and other types with an After method.
func After[T interface{ After(T) bool }](got, want T) Checker {
	return &orderChecker[T]{argPairOf(got, want), T.After, "got is not after want"}
}

type orderChecker[T any] struct {
	argPair[T, T]
	matches func(T, T) bool
	failure string
}

func (c *orderChecker[T]) Check(func(string, any)) error {
	if c.matches(c.got, c.want) {
		return nil
	}
	return errors.New(c.failure)
}
