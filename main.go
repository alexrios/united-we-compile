package main

/*
#include <stdlib.h>
*/
import "C"
import "fmt"

func main() {
	Seed(1)
	fmt.Printf("%d days since last CGO issues \n", Random())
}

func Random() int {
	return int(C.random())
}

func Seed(i int) {
	C.srandom(C.uint(i))
}
