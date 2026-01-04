package repl

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "shariq WHAT is this       ",
			expected: []string{"shariq", "what", "is", "this"},
		},
		{
			input:    "TesTing weird    split  spaces?  ",
			expected: []string{"testing", "weird", "split", "spaces?"},
		},
		{
			input:    "   more WEIRDNESS with the    spacing sss !!! ",
			expected: []string{"more", "weirdness", "with", "the", "spacing", "sss", "!!!"},
		},
	}

	for _, c := range cases {
		output := cleanInput(c.input)

		for i := range c.expected {
			word := output[i]
			expected := c.expected[i]

			if word != expected {
				t.Errorf("FAILED\ninput: %v\nexpected: %s\ngot: %v", c.input, c.expected, output)
			}
		}
	}
}
