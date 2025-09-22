# Guessing Game in Go

This project is a simple number guessing game written in Go. The user must guess a random number between 0 and 9. There are 4 attempts to find the correct value.

## How it works

- The program generates a random number between 0 and 9.
- The user enters a number each turn.
- If the entered value is not between 0 and 9, an error message is displayed.
- After each attempt, the program indicates if the target value is higher or lower.
- The game ends if the user finds the correct value or runs out of attempts.

## Run the game

Make sure you have Go installed on your machine.

To run the program:

```bash
go run main.go
```