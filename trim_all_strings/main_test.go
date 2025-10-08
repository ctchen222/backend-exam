package main

import (
	"testing"
)

func TestTrimAllStrings_SimpleStruct(t *testing.T) {
	type Simple struct {
		A string
		B string
	}
	s := &Simple{
		A: "  hello  ",
		B: "  world  ",
	}
	TrimAllStrings(s)
	if s.A != "hello" || s.B != "world" {
		t.Errorf("Expected strings to be trimmed, but got A='%s', B='%s'", s.A, s.B)
	}
}

func TestTrimAllStrings_NestedStruct(t *testing.T) {
	type Inner struct {
		C string
	}
	type Outer struct {
		A string
		B Inner
	}
	o := Outer{
		A: "  outer  ",
		B: Inner{
			C: "  inner  ",
		},
	}
	TrimAllStrings(&o)
	if o.A != "outer" || o.B.C != "inner" {
		t.Errorf("Expected strings to be trimmed, but got A='%s', B.C='%s'", o.A, o.B.C)
	}
}

func TestTrimAllStrings_NestedStructPointer(t *testing.T) {
	type Inner struct {
		C string
	}
	type Outer struct {
		A string
		B *Inner
	}
	o := &Outer{
		A: "  outer  ",
		B: &Inner{
			C: "  inner  ",
		},
	}
	TrimAllStrings(o)
	if o.A != "outer" || o.B.C != "inner" {
		t.Errorf("Expected strings to be trimmed, but got A='%s', B.C='%s'", o.A, o.B.C)
	}
}

func TestTrimAllStrings_CyclicStruct(t *testing.T) {
	type Node struct {
		Name string
		Next *Node
	}
	n1 := &Node{Name: "  n1  ", Next: nil}
	n2 := &Node{Name: "  n2  ", Next: n1}
	n1.Next = n2

	TrimAllStrings(n1)

	if n1.Name != "n1" || n2.Name != "n2" {
		t.Errorf("Expected strings to be trimmed in cyclic structure, but got n1.Name='%s', n2.Name='%s'", n1.Name, n2.Name)
	}
}

func TestTrimAllStrings_NilPointerInStruct(t *testing.T) {
	type Node struct {
		Name string
		Next *Node
	}
	n := &Node{Name: "  n1  ", Next: nil}
	TrimAllStrings(n)
	if n.Name != "n1" {
		t.Errorf("Expected string to be trimmed, but got n.Name='%s'", n.Name)
	}
}
