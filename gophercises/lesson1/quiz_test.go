package main

import (
	"slices"
	"strings"
	"testing"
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
	t.Run("quiz of wrong answer", func(t *testing.T) {

	})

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
