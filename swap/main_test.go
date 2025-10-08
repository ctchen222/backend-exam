package main

import (
	"testing"
)

func Test_swap_int(t *testing.T) {
	a := 10
	b := 20

	swap(&a, &b)

	if a != 20 || b != 10 {
		t.Errorf("swap() did not swap values correctly. Got a = %d, b = %d", a, b)
	}
}

func Test_swap_string(t *testing.T) {
	a := "hello"
	b := "world"

	swap(&a, &b)

	if a != "world" || b != "hello" {
		t.Errorf("swap() did not swap values correctly. Got a = %s, b = %s", a, b)
	}
}

func Test_swap_panic_nil(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic")
		}
	}()

	var a *int
	var b *int
	swap(a, b)
}

func Test_swap_panic_one_nil(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic")
		}
	}()

	a := 10
	var b *int
	swap(&a, b)
}
