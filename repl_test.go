package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		output []string
	}{
		{
			input: " hello world ",
			output: []string{"hello", "world"},
		},
		{
			input: "look ahead                      ",
			output: []string{"look", "ahead"},
		},
		{
			input: "                     look behind",
			output: []string{"look", "behind"},
		},
		{
			input: "FIRE IN THE HOLE",
			output: []string{"fire", "in", "the", "hole"},
		},
	}

	for _,c := range cases{
		actual := cleanInput(c.input)
		if len(actual) != len(c.output) {
			t.Errorf("cleanInput(%q) length=%d, expected=%d. actual=%v expected=%v",
            c.input, len(actual), len(c.output), actual, c.output)
  	      continue
		}
		for i := range actual{
			word := actual[i]
			expectedWord := c.output[i]
			if word != expectedWord {
				t.Errorf("cleanInput(%q)[%d]=%q, expected %q", c.input, i, actual[i], c.output[i])
			}
		}
	}
}