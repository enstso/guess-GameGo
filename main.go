package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

/*
getRandomValue generates a random integer
between 0 and 9 using the current time as the seed.
*/
func getRandomValue() int {
	// Initialization of a random value based on the current time
	rand.New(rand.NewSource(time.Now().UnixNano()))
	return rand.Intn(10)
}

// isFound returns true if nbGiven is equal to nbWinning.
func isFound(nbGiven, nbWinning int) bool {
	if nbGiven != nbWinning {
		return false
	}
	return true
}

// feedbackValue prints feedback indicating
// if the guessed value is higher or lower than the winning value.
func feedbackValue(nbGiven, nbWinning int) {
	if nbGiven > nbWinning {
		println("Lower\n")
	} else {
		println("Higher\n")
	}
}

// isOver checks if the game is over
// and prints the appropriate message.
// Exits the program if the game ends.
func isOver(isFound bool, remainingAttempts, winningValue int) {
	if isFound {
		println("You Won!")
		os.Exit(0)
	} else {
		if remainingAttempts == 0 {
			println("Game Over. \n")
			fmt.Printf("The winning value was: %d\n", winningValue)
			os.Exit(0)
		} else {
			fmt.Printf("Remaining attempts: %d\n", remainingAttempts)
		}
	}
}

func main() {
	// Number Guessing Game in Go

	// Declare variables for remaining attempts, the winning value, and if the value is found
	var remainingAttempts = 3
	var winningValue = getRandomValue()
	var isFoundValue bool

	// Loop while there are remaining attempts
	for remainingAttempts > 0 {
		// Prompt the user to enter a value
		var givenValue int
		println("Give a value: ")
		_, err := fmt.Scanf("%d", &givenValue)
		if err != nil {
			return
		}
		// Check if the entered value is within the allowed range
		if givenValue < 0 || givenValue > 9 {
			println("Value must be between 0 and 9. \n")
			continue
		}

		// Check if the guessed value matches the winning value
		isFoundValue = isFound(givenValue, winningValue)

		// Decrement the number of remaining attempts
		remainingAttempts--

		/*
			Call isOver to check if the game is won or lost:
			- If the guessed value is correct, print "You Won!" and exit.
			- If not, print the number of remaining attempts.
			- If no attempts remain, print "Game Over" and reveal the winning value, then exit.
		*/
		isOver(isFoundValue, remainingAttempts, winningValue)

		// Call feedbackValue to inform the user if their guess is higher or lower than the winning value.
		feedbackValue(givenValue, winningValue)
	}

}
