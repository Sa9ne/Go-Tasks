package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/fatih/color"
)

type GameResult struct {
	Result       bool   `json:"won"`
	SecretNumber int    `json:"secret_number"`
	AllNumbers   []int  `json:"all_numbers"`
	AttemptUsed  int    `json:"attempts_used"`
	Difficulty   string `json:"difficulty"`
}

func main() {
	playAgain := true

	for playAgain {
		var allNumbers []int
		var number int

		attempt, ranges, difficulty := SelectDifficult()
		secret_number := rand.IntN(ranges) + 1
		won := false

		for attempt > 0 && !won {
			number, allNumbers = SelectedNumber(ranges, allNumbers)
			won = WinChecker(number, secret_number, allNumbers)

			if won {
				color.Green("Congratulations, you win!")
			} else {
				attempt--
				fmt.Printf("You have %v attempts left\n", attempt)
			}
		}

		if !won {
			color.Red("You lost! Secret number was %v\n", secret_number)
		}

		playAgain = PlayAgain(won, secret_number, allNumbers, difficulty)
	}
}

func SelectedNumber(ranges int, allNumbers []int) (int, []int) {
	for {
		var number int

		fmt.Print("Guess the right number: ")
		_, err := fmt.Scan(&number)

		if err != nil {
			fmt.Println("Please enter a valid integer")
		} else if number < 1 || number > ranges {
			fmt.Printf("Number can be from 1 to %v\n", ranges)
		} else {
			allNumbers = append(allNumbers, number)
			return number, allNumbers
		}
	}
}

func WinChecker(number, secret_number int, allNumbers []int) bool {
	if number == secret_number {
		return true
	}

	difference := secret_number - number
	if difference < 0 {
		difference = -difference
	}

	if difference <= 5 {
		fmt.Println("🔥 Hot")
	} else if difference > 5 && difference <= 15 {
		fmt.Println("🙂 Warm")
	} else {
		fmt.Println("❄️ Cold")
	}

	if number < secret_number {
		color.Yellow("Secret number is greater 👆")
	} else {
		color.Yellow("Secret number is smaller 👇")
	}

	fmt.Print("Last attempts: ")
	for _, n := range allNumbers {
		fmt.Printf("%v ", n)
	}
	fmt.Print("\n")

	return false
}

func SelectDifficult() (int, int, string) {
	for {
		var difficultLevel string

		fmt.Println("Select a difficulty level:\n Easy = 1 - 50 , 15 attempt\n Medium = 1 - 100, 10 attempt\n Hard = 1 - 200, 5 attempt\nChoose one of this: ")
		fmt.Scan(&difficultLevel)
		difficultLevel = strings.ToLower(difficultLevel)

		switch difficultLevel {
		case "easy":
			return 15, 50, "Easy"
		case "medium":
			return 10, 100, "Medium"
		case "hard":
			return 5, 200, "Hard"
		default:
			fmt.Println("Write: Easy, Medium or High")
		}
	}
}

func PlayAgain(won bool, secret_number int, allNumbers []int, difficulty string) bool {

	result := GameResult{
		Result:       won,
		SecretNumber: secret_number,
		AllNumbers:   allNumbers,
		AttemptUsed:  len(allNumbers),
		Difficulty:   difficulty,
	}

	err := SaveResult(result)
	if err != nil {
		fmt.Println("Failed to save result:", err)
	} else {
		fmt.Println("Game result saved!")
	}

	for {
		var choice string
		fmt.Println("Are you wanna play again?\nYes or No")
		fmt.Scan(&choice)

		choice = strings.ToLower(choice)

		switch choice {
		case "yes":
			return true
		case "no":
			return false
		default:
			fmt.Println("Select: Yes or No")
		}
	}
}

func SaveResult(result GameResult) error {
	data, err := json.MarshalIndent(result, "", "   ")

	if err != nil {
		return err
	}

	err = os.MkdirAll("result", 0755)
	if err != nil {
		return err
	}

	return os.WriteFile("result/result.json", data, 0644)
}
