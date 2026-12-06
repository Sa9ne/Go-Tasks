package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
)

type GameResult struct {
	Result       bool      `json:"won"`
	SecretNumber int       `json:"secret_number"`
	AllNumbers   []int     `json:"all_numbers"`
	AttemptUsed  int       `json:"attempts_used"`
	Difficulty   string    `json:"difficulty"`
	Date         time.Time `json:"date"`
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	playAgain := true

	for playAgain {
		var allNumbers []int
		var number int

		attempt, ranges, difficulty, ok := SelectDifficult(scanner)

		if !ok {
			return
		}

		secret_number := GenerateNumber(ranges)
		won := false

		for attempt > 0 && !won {
			number, allNumbers, ok = SelectedNumber(ranges, allNumbers, scanner)

			if !ok {
				return
			}

			won = WinChecker(number, secret_number)

			if won {
				color.Green("Congratulations, you win!")
			} else {
				attempt--

				fmt.Println(DirectionHint(number, secret_number))
				fmt.Println(TemperatureHint(number, secret_number))

				PrintHistory(allNumbers)

				color.Yellow("You have %v attempts left", attempt)
			}
		}

		if !won {
			color.Red("You lost! Secret number was %v\n", secret_number)
		}

		playAgain = PlayAgain(won, secret_number, allNumbers, difficulty, scanner)
	}
}

func GenerateNumber(ranges int) int {
	return rand.IntN(ranges) + 1
}

func SelectedNumber(ranges int, allNumbers []int, scanner *bufio.Scanner) (int, []int, bool) {
	for {
		fmt.Print("Guess the right number: ")

		if !scanner.Scan() {
			return 0, allNumbers, false
		}

		input := strings.TrimSpace(scanner.Text())
		number, err := strconv.Atoi(input)

		if err != nil {
			fmt.Println("Please enter a valid integer")
		} else if number < 1 || number > ranges {
			fmt.Printf("Number can be from 1 to %v\n", ranges)
		} else {
			allNumbers = append(allNumbers, number)
			return number, allNumbers, true
		}
	}
}

func WinChecker(number, secret_number int) bool {
	return number == secret_number
}

func DirectionHint(number, secret_number int) string {

	if number < secret_number {
		return "Secret number is greater"
	}

	if number > secret_number {
		return "Secret number is smaller"
	}

	return ""
}

func TemperatureHint(number, secret_number int) string {
	distance := secret_number - number

	if distance < 0 {
		distance = -distance
	}

	if distance <= 5 {
		return "🔥 Hot"
	} else if distance <= 15 {
		return "🙂 Warm"
	} else {
		return "❄️ Cold"
	}
}

func PrintHistory(allNumbers []int) {
	fmt.Println("Last attempts:", allNumbers)
}

func SelectDifficult(scanner *bufio.Scanner) (int, int, string, bool) {
	for {
		fmt.Println("Select a difficulty level:\n Easy = 1 - 50 , 15 attempt\n Medium = 1 - 100, 10 attempt\n Hard = 1 - 200, 5 attempt\nChoose one of this: ")

		if !scanner.Scan() {
			return 0, 0, "", false
		}

		difficultLevel := strings.ToLower(
			strings.TrimSpace(scanner.Text()),
		)

		switch difficultLevel {
		case "easy":
			return 15, 50, "Easy", true
		case "medium":
			return 10, 100, "Medium", true
		case "hard":
			return 5, 200, "Hard", true
		default:
			fmt.Println("Write: Easy, Medium or Hard")
		}
	}
}

func PlayAgain(won bool, secret_number int, allNumbers []int, difficulty string, scanner *bufio.Scanner) bool {

	result := GameResult{
		Result:       won,
		SecretNumber: secret_number,
		AllNumbers:   allNumbers,
		AttemptUsed:  len(allNumbers),
		Difficulty:   difficulty,
		Date:         time.Now(),
	}

	err := SaveResult(result)
	if err != nil {
		fmt.Println("Failed to save result:", err)
	} else {
		fmt.Println("Game result saved!")
	}

	for {
		fmt.Println("Are you wanna play again?\nYes or No")
		if !scanner.Scan() {
			return false
		}

		choice := strings.ToLower(
			strings.TrimSpace(scanner.Text()),
		)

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
	var results []GameResult

	data, err := os.ReadFile("results.json")
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if err == nil {
		err = json.Unmarshal(data, &results)

		if err != nil {
			return err
		}
	}

	results = append(results, result)

	data, err = json.MarshalIndent(results, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile("results.json", data, 0644)
}
