package main

import (
	"fmt"
)

func main() {
	name := GetName()
	fmt.Println("Hello Welcome to the Slot Machine", name)

	fmt.Println("----------------")

	symbols := map[string]uint{
		"A": 4,
		"B": 7,
		"C": 12,
		"D": 20,
	}

	symbolArr := GenerateSymbolArray(symbols)

	mutipliers := map[string]uint{
		"A": 20,
		"B": 10,
		"C": 5,
		"D": 2,
	}

	balance := uint(200)

	for balance > 0 {
		bet := GetBet(balance)

		if bet == 0 {
			break
		}

		balance -= bet
		spin := GetSpin(symbolArr, 3, 3)
		PrintSpin(spin)

		winningLines := CheckWin(spin, mutipliers)
		fmt.Println(winningLines)

		for i, multi := range winningLines {
			win := multi * bet
			balance += win
			if multi > 0 {
				fmt.Printf("Won $%d (%dx) on Line #%d\n", win, multi, i+1)
			}
		}

	}

	fmt.Printf("You left with $%d\n", balance)
}
