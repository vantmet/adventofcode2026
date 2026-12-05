package main

import "testing"

func TestPressButton(t *testing.T) {
	tests := []struct {
		name   string
		value  int
		button string
		want   int
	}{
		{name: "append from zero", value: 0, button: "[3]", want: 3},
		{name: "append to non-zero", value: 3, button: "[3]", want: 33},
		{name: "multiply zero", value: 0, button: "[*11]", want: 0},
		{name: "multiply non-zero", value: 123, button: "[*11]", want: 1353},
		{name: "divide rounds down", value: 118, button: "[/7]", want: 16},
		{name: "divide again", value: 16, button: "[/7]", want: 2},
		{name: "replace digits in multi-digit", value: 101, button: "[1->8]", want: 808},
		{name: "replace zero", value: 0, button: "[0->8]", want: 8},
		{name: "octal first press", value: 123, button: "[oct]", want: 173},
		{name: "octal second press", value: 173, button: "[oct]", want: 255},
		{name: "octal zero", value: 0, button: "[oct]", want: 0},
		{name: "bksp three digits", value: 268, button: "[bksp]", want: 26},
		{name: "bksp two digits", value: 26, button: "[bksp]", want: 2},
		{name: "bksp single digit", value: 2, button: "[bksp]", want: 0},
		{name: "bksp zero", value: 0, button: "[bksp]", want: 0},
		{name: "4-digit limit allows 4 digits", value: 4096, button: "[*2]", want: 8192},
		{name: "4-digit limit blocks 5 digits on multiply", value: 8192, button: "[*2]", want: 8192},
		{name: "4-digit limit blocks 5 digits on append", value: 9999, button: "[9]", want: 9999},
		{name: "4-digit limit blocks 5 digits on octal", value: 9999, button: "[oct]", want: 9999},
		{name: "4-digit limit blocks 5+ digits on replace", value: 999, button: "[9->10]", want: 999},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := pressButton(tc.value, tc.button)
			if got != tc.want {
				t.Errorf("pressButton(%d, %q) = %d, want %d", tc.value, tc.button, got, tc.want)
			}
		})
	}
}

func TestPressSequence(t *testing.T) {
	tests := []struct {
		name    string
		buttons []string
		want    int
	}{
		{name: "no buttons", buttons: nil, want: 0},
		{name: "reach 1", buttons: []string{"[9]", "[oct]", "[bksp]"}, want: 1},
		{name: "reach 2", buttons: []string{"[9]", "[/2]", "[/2]"}, want: 2},
		{name: "reach 5", buttons: []string{"[9]", "[oct]", "[/2]"}, want: 5},
		{name: "reach 8", buttons: []string{"[9]", "[*9]", "[bksp]"}, want: 8},
		{name: "reach 13", buttons: []string{"[9]", "[oct]", "[oct]"}, want: 13},
		{name: "reach 36", buttons: []string{"[9]", "[/2]", "[*9]"}, want: 36},
		{name: "reach 40", buttons: []string{"[9]", "[*9]", "[/2]"}, want: 40},
		{name: "reach 49", buttons: []string{"[9]", "[9]", "[/2]"}, want: 49},
		{name: "reach 89", buttons: []string{"[9]", "[*9]", "[1->9]"}, want: 89},
		{name: "reach 119", buttons: []string{"[9]", "[oct]", "[9]"}, want: 119},
		{name: "reach 121", buttons: []string{"[9]", "[*9]", "[oct]"}, want: 121},
		{name: "reach 143", buttons: []string{"[9]", "[9]", "[oct]"}, want: 143},
		{name: "reach 729", buttons: []string{"[9]", "[*9]", "[*9]"}, want: 729},
		{name: "reach 819", buttons: []string{"[9]", "[*9]", "[9]"}, want: 819},
		{name: "reach 891", buttons: []string{"[9]", "[9]", "[*9]"}, want: 891},
		{name: "reach 999", buttons: []string{"[9]", "[9]", "[9]"}, want: 999},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			val := 0
			for _, b := range tc.buttons {
				val = pressButton(val, b)
			}
			if val != tc.want {
				t.Errorf("sequence %v = %d, want %d", tc.buttons, val, tc.want)
			}
		})
	}
}

func TestSumReachable(t *testing.T) {
	exampleInput := "[9] [*9] [/2] [1->9] [oct] [bksp]"

	tests := []struct {
		name       string
		input      string
		maxPresses int
		want       int
	}{
		{name: "zero presses", input: exampleInput, maxPresses: 0, want: 0},
		{name: "one press", input: exampleInput, maxPresses: 1, want: 9},
		{name: "two presses", input: exampleInput, maxPresses: 2, want: 204},
		{name: "readme example (three presses)", input: exampleInput, maxPresses: 3, want: 4268},
		// maxPresses < 0 indicates no press limit (Part 2)
		{name: "readme part 2 (unlimited presses)", input: exampleInput, maxPresses: -1, want: 35332647},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := sumReachable(tc.input, tc.maxPresses)
			if got != tc.want {
				t.Errorf("sumReachable(%q, %d) = %d, want %d", tc.input, tc.maxPresses, got, tc.want)
			}
		})
	}
}
