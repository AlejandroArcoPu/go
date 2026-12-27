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
		return nil, err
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

func runQuiz(records [][]string, limit time.Duration, in io.Reader, out io.Writer) (reason string, score int) {

	status, correct := make(chan string, 1), make(chan int, 1)

	go func() {
		correct <- 0

		for i, record := range records {
			p, userAnswer := problem{record[0], record[1]}, ""
			fmt.Fprintf(out, "Problem #%d: %s = ", i+1, p.question)
			fmt.Fscan(in, &userAnswer)
			if strings.EqualFold(strings.TrimSpace(userAnswer), strings.TrimSpace(p.answer)) {
				score = <-correct
				score++
				correct <- score
			}
		}

		status <- "Well done!"
	}()

	select {
	case reason = <-status:
	case <-time.After(limit):
		reason = "Time's up!"
	}
	score = <-correct

	return
}

func exit(mine error, original error) {
	fmt.Fprintf(os.Stderr, "%v: %v\n", mine, original)
	os.Exit(1)
}

func main() {

	file := flag.String("csv", "problems.csv", "a csv file in the format of (question,answer)")
	limit := flag.Int("limit", 30, "the limit for the quiz in seconds")
	shuffle := flag.Bool("shuffle", false, "shuffle quiz order")

	flag.Parse()

	openedFile, err := os.Open(*file)
	if err != nil {
		exit(ErrOpenFile, err)
	}
	defer openedFile.Close()

	records, err := getRecords(openedFile)
	if err != nil {
		exit(ErrReadRecords, err)
	}

	if *shuffle {
		records = shuffleRecords(records)
	}

	fmt.Println("Press ENTER to start the timer quiz")
	bufio.NewReader(os.Stdin).ReadBytes('\n')

	reason, score := runQuiz(records, time.Duration(*limit)*time.Second, os.Stdin, os.Stdout)

	fmt.Printf("%s You score %d out of %d.\n", reason, score, len(records))
}
