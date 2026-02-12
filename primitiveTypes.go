package main

import (
	"fmt"
	"reflect"
)

func solve() uint8 {

	var a uint8 = 10

	return a
}

func main() {
	a := solve()
	if reflect.TypeOf(a).Name() == "uint8" {
		fmt.Println(a)
	}
}
