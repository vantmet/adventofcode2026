package main

import (
	"fmt"
	"testing"
)

func TestHelloWorld(t *testing.T) {
	want := "Hello, World!"
	msg := Message()
	if msg != want {
		t.Errorf("HelloWorld() = %q, want %q", msg, want)
	}
}

func TestRobotTravelDistance(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"rrrrr", 30},
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
		{"rvvvbg", 33},
		{"rvgyyyoooo", 55},
		{"rrrvvvbbbgggyyyooo", 103},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			got := RobotTravelDistance(tt.program)
			if got != tt.want {
				t.Errorf("RobotTravelDistance() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRobotOptimisedDistance(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			prog := RobotPathOptimise(tt.program)
			fmt.Printf("Optimised program: %s\n", prog)
			got := RobotTravelDistance(prog)
			if got != tt.want {
				t.Errorf("RobotTravelDistance() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStepDistance(t *testing.T) {
	origintests := []struct {
		step string
		want int
	}{
		{"v", 5},
		{"b", 4},
		{"g", 3},
		{"y", 2},
		{"o", 1},
		{"r", 6},
	}

	for _, tt := range origintests {
		t.Run(tt.step, func(t *testing.T) {
			got := StepDistance("r", tt.step)
			if got != tt.want {
				t.Errorf("StepDistance() = %v, want %v", got, tt.want)
			}
		})
	}
}
