package main

import "fmt"

type Product struct{
	title string
	id string
	price float64
}
func main() {
	var hobies [3]string = [3]string{"Swiming", "coding", "football"}
	seperateHobies := hobies[1:]
	// seperateHobies2 := hobies[0:2]
	seperateHobies3 := hobies[:2]
	fmt.Println("No 1: ", hobies)
	fmt.Println("No 2-1: ", hobies[0])
	fmt.Println("No 2-2: ", seperateHobies)
	// fmt.Println("No 3-1", seperateHobies2)
	fmt.Println("No 3-2: ", seperateHobies3 )
		seperateHobies3 = seperateHobies3[1:3]
	fmt.Println("No 4: ", seperateHobies3 )

	// 5)
		goals := []string{"Go", "json"}
	goals[1] = "Golang"
	addGoal := goals
	finalGoal := append(addGoal, "PHP")
	fmt.Println("Array Goal:", finalGoal)

	// 6)
	products := []Product{
		{"first Product", 
		"a first product", 
		2.99},
		{"second Product", 
		"a second product", 
		122.99},
	}
	newProduct := Product{
		title : "third product",
		id : "a third product",
		price : 2.31,
	}
	addProduct := append(products, newProduct)
	fmt.Println(addProduct)
}