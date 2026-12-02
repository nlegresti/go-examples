package main

import "fmt"

func main() {

	price := 1000.0
	iva := 0.21

	ivaAmount, finalPrice := calculatePrice(price, iva)
	fmt.Printf(" Original Price: %.2f \n IVA: %.2f \n Tax Amount: %.2f\n Final Price: %.2f ", price, iva, ivaAmount, finalPrice)
}

// Creá una función llamada calculatePrice que:
// - Reciba el precio y la tasa de IVA como parámetros de tipo float64.
// - Calcule el importe correspondiente al IVA.
// - Calcule el precio final.
// - Devuelva ambos resultados.
// - Sea invocada desde tu función product().
func calculatePrice(price float64, iva float64) (float64, float64) {

	ivaAmount := price * iva
	finalPrice := price + ivaAmount

	return ivaAmount, finalPrice
}

// func printProductInfo() {
// 	var name = "Notebook"
// 	price := 1500.50
// 	stock := 10
// 	var isAvailable = true
// 	const iva = 0.21
// 	finalPrice := price * (1 + iva)
// 	fmt.Printf("Product: %s \nPrice: %.2f \nStock: %d \nIs Available: %t \nIVA: %.2f \nFinal Price: %.2f", name, price, stock, isAvailable, iva, finalPrice)
// }
