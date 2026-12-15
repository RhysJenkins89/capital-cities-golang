package main

import (
	"fmt"
)

func main() {
	// i, j := 42, 2701
	// fmt.Println("i:", i, "j:", j)
	// fmt.Println("&i:", &i, "&j:", &j)
	// // Note that first I print the value of the two variables. Next, I print the address of the two variables. Think of it like this: the & operator means "the address of".

	// p := &i
	// fmt.Println("p:", p)
	// // This will print the address of i.

	// fmt.Println("*p:", *p)
	// // This will print the value at the address of i.
	// // Note that the * can be used in two ways. If it used before a type, *int, the whole thing represents a type. It is a pointer type with int as the base.
	// // If a * is used before a variable, *p, it is an operator that returns the value at which the pointer is pointing. This is called dereferencing. In programming, dereferencing means accessing or modifying the actual data stored at the memory location to which a pointer is pointing.

	userFirstName := "Rhys"
	fmt.Println("userFirstName:", userFirstName)
	fmt.Println("&userFirstName:", &userFirstName)

	pointer := &userFirstName
	fmt.Println("pointer:", pointer)

	fmt.Println("*pointer:", *pointer)

	// Note that we could change the value of whatever a pointer is pointing to. For example:
	// *pointer = "Wyatt"
	// fmt.Println(userFirstName)
	// This would, of course, be the same as the following:
	// userFirstName = "Wyatt"
}
