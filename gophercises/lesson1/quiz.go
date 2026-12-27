package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"time"
)

var (
	ErrOpenFile    = errors.New("error opening file")
	ErrReadRecords = errors.New("error reading records")
	ErrNoRecords   = errors.New("error records not found")
)

type problem struct {
	question, answer string
}

func getRecords(file io.Reader) (records [][]string, err error) {

	reader := csv.NewReader(file)
	records, err = reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%v: %v", ErrReadRecords, err)
	}

	if len(records) > 1 {
		records = records[1:]
	} else {
		return nil, ErrNoRecords
	}

	return
}

func shuffleRecords(records [][]string) [][]string {
	rand.Shuffle(len(records), func(i, j int) { records[i], records[j] = records[j], records[i] })
	return records
}

func runQuiz(quizStatus chan string, correct chan int, records [][]string) {

	var (
		correctAnswer int
	)

	correct <- 0
	for i, record := range records {
		p, userAnswer := problem{record[0], record[1]}, ""
		fmt.Fprintf(os.Stdout, "Problem #%d: %s = ", i+1, p.question)
		fmt.Fscan(os.Stdin, &userAnswer)
		if strings.EqualFold(strings.TrimSpace(userAnswer), strings.TrimSpace(p.answer)) {
			correctAnswer = <-correct
			correctAnswer++
			correct <- correctAnswer
		}
	}

	quizStatus <- "Well done!"
}

func main() {

	file := flag.String("csv", "problems.csv", "a csv file in the format of (question,answer)")
	limit := flag.Int("limit", 30, "the limit for the quiz in seconds")
	shuffle := flag.Bool("shuffle", false, "shuffle quiz order")

	flag.Parse()

	openedFile, err := os.Open(*file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v: %v\n", ErrOpenFile, err)
		os.Exit(1)
	}
	defer openedFile.Close()

	records, err := getRecords(openedFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	if *shuffle {
		records = shuffleRecords(records)
	}

	fmt.Println("Press ENTER to start the timer quiz")
	bufio.NewReader(os.Stdin).ReadBytes('\n')

	quizStatus := make(chan string, 1)
	correct := make(chan int, 1)
	reason, correctAnswer := "", 0

	go runQuiz(quizStatus, correct, records)

	select {
	case reason = <-quizStatus:
	case <-time.After(time.Duration(*limit) * time.Second):
		reason = "Time's up!"
	}
	correctAnswer = <-correct
	fmt.Printf("%s You score %d out of %d.\n", reason, correctAnswer, len(records))
}
