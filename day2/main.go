package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	fmt.Println(Message())
	fmt.Println("The Robot travels:", RobotTravelDistance(getInput()))
	newProgram := RobotPathOptimise(getInput())
	fmt.Println("The Robot now travels:", RobotTravelDistance(newProgram))

}

func getInput() string {
	b, err := os.ReadFile("input.txt") // just pass the file name
	if err != nil {
		fmt.Print(err)
	}
	return string(b)
}

func Message() string {
	return "Hello, World!"
}

func RobotTravelDistance(program string) int {
	fmt.Println("Robot program selected:", program)
	var distance = 0
	CalculateDistance(program, &distance)

	return distance

}

func CalculateDistance(program string, distance *int) {
	cp := "r"
	for _, step := range program {
		stepDistance := StepDistance(cp, string(step))
		*distance += stepDistance
		cp = string(step)
	}
}

func StepDistance(cp string, step string) int {
	var distance = 0
	var cpint = 0
	waypointsbase := []string{"r", "o", "y", "g", "b", "v"}

	for i, waypoint := range waypointsbase {
		if waypoint == cp {
			cpint = i
			break
		}
	}
	for i, waypoint := range waypointsbase {
		if waypoint == step {
			if i == cpint {
				distance = 6
			} else {
				distance = i - cpint
			}
			if distance < 0 {
				distance = 6 + distance
			}
			break
		}
	}
	//fmt.Printf("Starting point: %s, Distance: %d\n", waypointsbase[cpint], distance)

	return distance
}

// RobotPathOptimise rearranges the program instructions by greedily selecting
// the remaining waypoint color that maximizes the distance from the current position.
func RobotPathOptimise(program string) string {
	waypoints := []string{"r", "o", "y", "g", "b", "v"}
	counts := make(map[string]int, len(waypoints))
	total := 0

	for _, step := range program {
		c := string(step)
		switch c {
		case "r", "o", "y", "g", "b", "v":
			counts[c]++
			total++
		}
	}

	var optimised strings.Builder
	optimised.Grow(total)

	cp := "r"
	for total > 0 {
		bestColor := ""
		bestDist := -1
		for _, color := range waypoints {
			if counts[color] == 0 {
				continue
			}
			dist := StepDistance(cp, color)
			if dist > bestDist {
				bestDist = dist
				bestColor = color
			}
		}
		optimised.WriteString(bestColor)
		counts[bestColor]--
		total--
		cp = bestColor
	}

	return optimised.String()
}
