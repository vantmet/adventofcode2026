package main

import (
	"strings"
	"testing"
)

func TestCountSquares(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "1 square - outer corners",
			input: strings.Join([]string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			}, "\n"),
			want: 1,
		},
		{
			name: "1 square - offset 4x4",
			input: strings.Join([]string{
				".#..#",
				".....",
				".....",
				".#..#",
				".....",
			}, "\n"),
			want: 1,
		},
		{
			name: "1 square - small 2x2",
			input: strings.Join([]string{
				".....",
				".....",
				".##..",
				".##..",
				".....",
			}, "\n"),
			want: 1,
		},
		{
			name: "1 square - dense grid",
			input: strings.Join([]string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			}, "\n"),
			want: 1,
		},
		{
			name: "2 squares - concentric",
			input: strings.Join([]string{
				"#..#",
				".##.",
				".##.",
				"#..#",
			}, "\n"),
			want: 2,
		},
		{
			name: "2 squares - overlapping corner",
			input: strings.Join([]string{
				"#...#",
				".....",
				"..#.#",
				".....",
				"#.#.#",
			}, "\n"),
			want: 2,
		},
		{
			name: "2 squares - interlocking 7x7",
			input: strings.Join([]string{
				"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#",
			}, "\n"),
			want: 2,
		},
		{
			name: "2 squares - mixed positions",
			input: strings.Join([]string{
				".##..",
				".##.#",
				".....",
				"#.##.",
				"..##.",
			}, "\n"),
			want: 2,
		},
		{
			name: "5 squares - four small and one large",
			input: strings.Join([]string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#",
			}, "\n"),
			want: 5,
		},
		{
			name: "30 squares - full 5x5 grid",
			input: strings.Join([]string{
				"#####",
				"#####",
				"#####",
				"#####",
				"#####",
			}, "\n"),
			want: 30,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := countSquares(tc.input, false); got != tc.want {
				t.Errorf("countSquares(..., false) = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestCountAllSquares(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "1 square - grid-aligned outer corners",
			input: strings.Join([]string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			}, "\n"),
			want: 1,
		},
		{
			name: "1 square - knight-move rotation",
			input: strings.Join([]string{
				".#...",
				"....#",
				".....",
				"#....",
				"...#.",
			}, "\n"),
			want: 1,
		},
		{
			name: "1 square - 45-degree diamond",
			input: strings.Join([]string{
				"..#..",
				".....",
				"#...#",
				".....",
				"..#..",
			}, "\n"),
			want: 1,
		},
		{
			name: "1 square - rotated 7x7",
			input: strings.Join([]string{
				"....#..",
				".......",
				"#......",
				".......",
				"......#",
				".......",
				"..#....",
			}, "\n"),
			want: 1,
		},
		{
			name: "6 squares - 3x3 lattice with diamond",
			input: strings.Join([]string{
				"#..#..#",
				".......",
				".......",
				"#..#..#",
				".......",
				".......",
				"#..#..#",
			}, "\n"),
			want: 6,
		},
		{
			name: "6 squares - rotated 7x7 cluster",
			input: strings.Join([]string{
				"..#....",
				"....#..",
				".#....#",
				"...#...",
				"#....#.",
				"..#....",
				"....#..",
			}, "\n"),
			want: 6,
		},
		{
			name: "5 squares - dense 5x5 grid",
			input: strings.Join([]string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			}, "\n"),
			want: 5,
		},
		{
			name: "196 squares - full 7x7 grid",
			input: strings.Join([]string{
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
			}, "\n"),
			want: 196,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := countSquares(tc.input, true); got != tc.want {
				t.Errorf("countSquares(..., true) = %d, want %d", got, tc.want)
			}
		})
	}
}
