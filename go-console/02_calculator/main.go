package main

import "fmt"

func main() {
	for {
		fmt.Printf("===== Calculator===== \n Enter choice:\n")
		fmt.Println("Type 0 to exit")
		fmt.Println("Type 1 for sum")
		fmt.Println("Type 2 for difference")
		fmt.Println("Type 3 for multiply")
		fmt.Println("Type 4 for divide")
		fmt.Print("Enter your choice: ")
		var choice int
		fmt.Scan(&choice)

		if choice == 0 {
			fmt.Println("Exiting...")
			break
		}

		if choice < 1 || choice > 4 {
			fmt.Println("Please try other options...")
			continue
		}

		var a, b float64
		fmt.Println("Enter a: ")
		fmt.Scan(&a)
		fmt.Println("Enter b: ")
		fmt.Scan(&b)

		switch choice {
		case 1:
			fmt.Printf("result: %.2f", a+b)
		case 2:
			fmt.Printf("result: %.2f", a-b)
		case 3:
			fmt.Printf("result: %.2f", a*b)
		case 4:
			if b == 0 {
				fmt.Println("Divide by 0 error")
			} else {
				fmt.Printf("result: %.2f", a/b)
			}
		}
		fmt.Println()
	}
}
