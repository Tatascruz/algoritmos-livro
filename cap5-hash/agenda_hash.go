package main

import "fmt"

func main() {

	agenda := map[string]int{
		"Maria":  9999,
		"Flavia": 8888,
		"Joana":  7777,
	}

	fmt.Println("Telefone da Flavia:", agenda["Flavia"])
}
