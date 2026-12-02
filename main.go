package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	product()
}

func product() {
	var name = "Notebook"
	price := 1500.50
	stock := 10
	var isAvailable = true
	const iva = 0.21

	finalPrice := price * (1 + iva)

	fmt.Printf("Product: %s \nPrice: %.2f \nStock: %d \nIs Available: %t \nIVA: %.2f \nFinal Price: %.2f", name, price, stock, isAvailable, iva, finalPrice)
}
