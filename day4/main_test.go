package main

import "testing"

func TestMinInstructions(t *testing.T) {
	tests := []struct {
		barcode string
		want    int
	}{
		{barcode: "rgbrgbrgbr", want: 3},
		{barcode: "?rv", want: 2},
		{barcode: "o??v???y", want: 5},
		{barcode: "??bg?v??", want: 4},
		{barcode: "??b?????", want: 1},
		{barcode: "???", want: 1},
	}

	for _, tc := range tests {
		t.Run(tc.barcode, func(t *testing.T) {
			got := minInstructions(tc.barcode)
			if got != tc.want {
				t.Errorf("minInstructions(%q) = %d, want %d", tc.barcode, got, tc.want)
			}
		})
	}
}

func TestTotalInstructions(t *testing.T) {
	input := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

	want := 16
	got := totalInstructions(input)
	if got != want {
		t.Errorf("totalInstructions() = %d, want %d", got, want)
	}
}
