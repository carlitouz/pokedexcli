package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "   hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "I DON'T MIND",
			expected: []string{"i", "don't", "mind"},
		},
		{
			input:    "tEsTiNg  with WORDS",
			expected: []string{"testing", "with", "words"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("\nLengths do not match.\nExpected length: %d\nActual length: %d", len(c.expected), len(actual))
			t.Errorf("\n\nExpected: %v\nActual: %v\n", actual, c)
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("\nWords do not match.\nExpected: %s\nActual: %s", expectedWord, word)
				return
			}
		}
	}

}
