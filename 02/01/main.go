package main

import (
	"errors"
	"fmt"
	"os"
)

// r = 0, o = 1, y = 2, g = 3, b = 4, v = 5
func byte_to_ring_position(b byte) (int, error) {
	switch s := string(b); s {
	case "r":
		return 0, nil
	case "o":
		return 1, nil
	case "y":
		return 2, nil
	case "g":
		return 3, nil
	case "b":
		return 4, nil
	case "v":
		return 5, nil
	default:
		return -1, errors.New("Unknown color byte")
	}
}

// increments ring position until next color
// returns number of steps walked
func roygbv_ring_walk(ring_position *int, next_color int) int {
	var steps int

	if next_color > *ring_position {
		steps = next_color - *ring_position
	} else if next_color < *ring_position {
		steps = (next_color + 1) + (5 - *ring_position)
	} else {
		return 6
	}

	*ring_position = next_color
	return steps

}

func main() {
	ring_position := 0
	total_steps := 0

	data, err := os.ReadFile("input.txt")

	if err != nil {
		fmt.Println(err)
		return
	}

	for _, b := range data {
		color, err := byte_to_ring_position(b)
		if err == nil {
			total_steps += roygbv_ring_walk(&ring_position, color)
		}
	}

	fmt.Println("total steps taken: " + fmt.Sprintf("%d", total_steps))
}
