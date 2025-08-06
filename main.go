package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Question struct {
	Question string
	Options  []string
	Answer   int
}

type QuizState struct {
	Name      string
	Points    int
	Questions []Question
}

func (g *QuizState) Init() {
	fmt.Println("Initializing.. Type your name")
	reader := bufio.NewReader(os.Stdin)
	name, err := reader.ReadString('\n')
	name = name[:len(name)-1]

	if err != nil {
		panic("Error reading input")
	}

	g.Name = name

	fmt.Printf("Welcome %s\n", g.Name)

}

func (g *QuizState) ProccessCSV() {
	f, err := os.Open("go-quickguiz.csv")
	if err != nil {
		panic("Error opening CSV file")
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		panic("Error reading CSV file")
	}
	for index, record := range records {
		if index > 0 { // Skip header
			correctAnswer, _ := intValidation(record[5])
			question := Question{
				Question: record[0],
				Options:  record[1:5],
				Answer:   correctAnswer,
			}
			g.Questions = append(g.Questions, question)
		}
	}
}

func intValidation(s string) (int, error) {
	i, err := strconv.Atoi(s)
	if i < 1 || i > 4 {
		return 0, errors.New("you must type a number between 1 and 4")
	}
	if err != nil {
		return 0, errors.New("you must type a int number")
	}

	return i, nil
}

func (g *QuizState) Run() {
	fmt.Println("Starting quiz...you have 10 seconds to answer each question.")

	for i, question := range g.Questions {
		fmt.Printf("\033[33mQuestion %d: %s\n\033[0m", i+1, question.Question)
		start := time.Now()

		for j, option := range question.Options {
			fmt.Printf("[%d]: %s\n", j+1, option)
		}
		fmt.Print("Select the correct answer (1-4): ")
		var answer int
		var err error

		for {
			reader := bufio.NewReader(os.Stdin)
			input, _ := reader.ReadString('\n')
			answer, err = intValidation(input[:len(input)-1]) // Remove newline character

			if err != nil {
				fmt.Println("Invalid input, please enter a number between 1 and 4.")
				continue
			}
			break
		}
		if answer == question.Answer {
			fmt.Println("\033[32mCorrect!\033[0m")
			fmt.Println("-------------------------")
			g.Points += 10
		} else {
			fmt.Printf("\033[31mWrong!\033[0m The correct answer was \033[0m%d: %s\n\033[m", question.Answer, question.Options[question.Answer-1])
			fmt.Println("-------------------------")
		}
		elapsed := time.Since(start)
		if elapsed > 10*time.Second {
			fmt.Println("\033[31mTime's up!\033[0m You took too long to answer.")
			fmt.Println("-------------------------")
			break
		}
	}

}

func main() {
	QuizState := &QuizState{Points: 0}
	go QuizState.ProccessCSV()
	QuizState.Init()
	QuizState.Run()

	fmt.Printf("Quiz finished! %s, you scored %d points.\n", QuizState.Name, QuizState.Points)
	if QuizState.Points >= 70 {
		fmt.Println("Congratulations! You are a quiz master!")
	} else {
		fmt.Println("Better luck next time!")
	}
	fmt.Println("Thank you for playing!")
}
