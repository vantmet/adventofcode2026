package main

import "fmt"

func main() {

	fmt.Println(Message())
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
	fmt.Printf("Starting point: %s, Distance: %d\n", waypointsbase[cpint], distance)

	return distance
}
