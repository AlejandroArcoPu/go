package main

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestGetRecords(t *testing.T) {

	t.Run("get records of empty file", func(t *testing.T) {
		statement := strings.NewReader("")
		got, err := getRecords(statement)
		want := [][]string{}

		assertRecords(t, got, want)
		assertError(t, err, ErrNoRecords)
	})
	t.Run("get records of a header line", func(t *testing.T) {
		statement := strings.NewReader("question,answer\n")
		got, err := getRecords(statement)
		want := [][]string{}

		assertRecords(t, got, want)
		assertError(t, err, ErrNoRecords)

	})

	t.Run("get records of multiple lines", func(t *testing.T) {
		statement := strings.NewReader("question,answer\n2+2,4\n3+3,6")
		got, err := getRecords(statement)
		want := [][]string{{"2+2", "4"}, {"3+3", "6"}}

		assertRecords(t, got, want)
		assertNoError(t, err)
	})

}

func TestRunQuiz(t *testing.T) {
	t.Run("normal quiz answer", func(t *testing.T) {
		limit := 20 * time.Second
		records := [][]string{{"2+2", "4"}, {"10+10", "20"}}
		in := strings.NewReader("4\n10\n")

		reasonGot, scoreGot := runQuiz(records, limit, in, &bytes.Buffer{})
		wantedReason, wantedScore := "Well done!", 1

		assertQuiz(t, reasonGot, wantedReason, scoreGot, wantedScore)

	})

	t.Run("timeout quiz", func(t *testing.T) {
		limit := 5 * time.Millisecond
		records := [][]string{{"2+2", "4"}, {"10+10", "20"}}
		in, _ := io.Pipe()

		reasonGot, scoreGot := runQuiz(records, limit, in, &bytes.Buffer{})
		wantedReason, wantedScore := "Time's up!", 0

		assertQuiz(t, reasonGot, wantedReason, scoreGot, wantedScore)
	})

	t.Run("quiz with spaces on answer", func(t *testing.T) {
		limit := 20 * time.Second
		records := [][]string{{"2+2", "4"}, {"10+10", "20"}}
		in := strings.NewReader("4 \n20 \n")

		reasonGot, scoreGot := runQuiz(records, limit, in, &bytes.Buffer{})
		wantedReason, wantedScore := "Well done!", 2

		assertQuiz(t, reasonGot, wantedReason, scoreGot, wantedScore)

	})

}

func assertQuiz(t testing.TB, gotS, wantS string, gotR, wantR int) {
	t.Helper()

	if gotS != wantS {
		t.Errorf("got %s, want %s", gotS, wantS)
	}

	if gotR != wantR {
		t.Errorf("got %d, want %d", gotR, wantR)
	}
}

func assertRecords(t testing.TB, got, want [][]string) {
	t.Helper()

	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func assertNoError(t testing.TB, got error) {
	t.Helper()

	if got != nil {
		t.Errorf("no error expected but got one: %v", got)
	}
}

func assertError(t testing.TB, got, want error) {
	t.Helper()

	if got == nil {
		t.Error("wanted an error but didn't get one")
	}

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
