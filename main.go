package main

import (
	"fmt"
)

func main() {

	var escolha int
	var escolha2 string
	var num1, num2, result float64

	for true {

		fmt.Println("Digite o numero da escolha da operação desejada:")

		fmt.Println(" 1 - soma \n 2 - subtração \n 3 - multiplicação \n 4 - divisão")
		fmt.Scan(&escolha)

		// está verificando se o valor digitado está dentro das escolhas possiveis ↓
		if escolha < 1 || escolha > 4 {
			fmt.Println("Valor inválido, por favor tente novamente.")
			continue
		}

		fmt.Println("Digite o primeiro numero: ")
		fmt.Scan(&num1)

		fmt.Println("Digite o segundo numero: ")
		fmt.Scan(&num2)

		switch escolha {

		case 1:
			result = num1 + num2
		case 2:
			result = num1 - num2
		case 3:
			result = num1 * num2
		case 4:
			result = num1 / num2
		}

		fmt.Printf("O resultado é : %2f", result)

		fmt.Println("\nDeseja realizar mais uma operação? (S ou N)")
		fmt.Scan(&escolha2)

		if escolha2 != "S" && escolha2 != "s" {
			break
		} else {
			continue
		}

	}

}
