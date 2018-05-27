package gods

import (
	"fmt"
	"testing"
)

func TestFixedStack(t *testing.T) {

	a := []int{1, 2, 3, 4, 5, 6, 7}

	fmt.Printf("Now Testing Fixed Stacks\n")

	s := NewFixedStack(5)

	for k, v := range a {
		m := v
		s.Push(v)
		if k > 4 {
			m = a[4]
		}
		i := s.Peek()
		if i.(int) != m {
			fmt.Printf("Top of the Stack is not correct %d %d\n", i.(int), m)
		}
	}
	fmt.Printf("Push done: Length of the stack is %d\n", s.Length())

	fmt.Printf("Now Popping\n")
	for e := s.Pop(); e != nil; e = s.Pop() {
		fmt.Printf("Popped Value is %d\n", e.(int))
	}

	if s.Length() != 0 {
		fmt.Printf("Length of the stack at the end is INCORRECT %d\n", s.Length())
	}
	fmt.Printf("Finished testing Fixed Stack\n")
}

func TestDynamicStack(t *testing.T) {
	a := []int{1, 2, 3, 4, 5, 6, 7}

	fmt.Printf("Now Testing Dynanic Stacks\n")

	s := NewDynamicStack()

	for _, v := range a {
		s.Push(v)
		i := s.Peek()
		if i.(int) != v {
			fmt.Printf("Top of the Stack is not correct Expected %d Got %d\n", v, i.(int))
		}
	}
	fmt.Printf("Push done: Length of the stack is %d\n", s.Length())

	fmt.Printf("Now Popping\n")
	for e := s.Pop(); e != nil; e = s.Pop() {
		fmt.Printf("Popped Value is %d\n", e.(int))
	}

	if s.Length() != 0 {
		fmt.Printf("Length of the stack at the end is INCORRECT %d\n", s.Length())
	}
	fmt.Printf("Finished testing Dynamic Stack\n")

}
