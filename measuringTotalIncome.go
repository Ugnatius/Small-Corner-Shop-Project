package main

import "fmt"

func main() {
	bubblegum := 202
	toffee := 118
	iceCream := 2250
	milkChocolate := 1680
	doughnut := 1075
	pancake := 80

	totalIncome := int64(bubblegum + toffee + iceCream + milkChocolate + doughnut + pancake)

	fmt.Printf("Earned amount:\n")
	fmt.Printf("Bubblegum: %d\n", bubblegum)
	fmt.Printf("Toffee: %d\n", toffee)
	fmt.Printf("IceCream: %d\n", iceCream)
	fmt.Printf("MilkChocolate: %d\n", milkChocolate)
	fmt.Printf("Doughnut: %d\n", doughnut)
	fmt.Printf("Panake: %d\n", pancake)

	fmt.Printf("Income: %d\n", totalIncome)
}
