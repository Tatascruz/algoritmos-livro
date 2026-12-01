package main

import "fmt"

func verificarEleitor(eleitor string, votaram map[string]bool) {
	if votaram[eleitor] {
		fmt.Println("Mande embora! Eleitor já votou")
	} else {
		votaram[eleitor] = true
		fmt.Println("Pode votar")
	}
}

func main() {
	votaram := make(map[string]bool)

	verificarEleitor("Maria", votaram)
	verificarEleitor("Flavia", votaram)
	verificarEleitor("Maria", votaram)
	verificarEleitor("Joana", votaram)
	verificarEleitor("Flavia", votaram)
}
