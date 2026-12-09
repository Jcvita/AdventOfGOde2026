package main

import (
	"errors"
	"fmt"
	"os"
)

func byte_to_reverse_ring_index(b byte) (int, error) {
	switch s := string(b); s {
	case "r":
		return 0, nil
	case "o":
		return 5, nil
	case "y":
		return 4, nil
	case "g":
		return 3, nil
	case "b":
		return 2, nil
	case "v":
		return 1, nil
	default:
		return -1, errors.New("Unknown color byte")
	}
}

// // r = 0, o = 1, y = 2, g = 3, b = 4, v = 5
// func byte_to_ring_position(b byte) (int, error) {

// }

// // increments ring position until next color
// // returns number of steps walked
// func roygbv_ring_walk(ring_position *int, next_color int) int {
// 	var steps int

// 	if next_color > *ring_position {
// 		steps = next_color - *ring_position
// 	} else if next_color < *ring_position {
// 		steps = (next_color + 1) + (5 - *ring_position)
// 	} else {
// 		return 6
// 	}

// 	*ring_position = next_color
// 	return steps

// }

// the total steps will be calculated by counting each of the colors, adding 6 for every r,
// then going through the colors backwards (r, v, b, g, y, o) and adding 6 minus distance to the next color for the first instance,
// then 6 times the remaining count

func main() {
	// {r, v, b, g, y, o}
	color_counts := []int{0, 0, 0, 0, 0, 0}

	data, err := os.ReadFile("input.txt")

	if err != nil {
		fmt.Println(err)
		return
	}

	for _, b := range data {
		indx, err := byte_to_reverse_ring_index(b)
		if err == nil {
			color_counts[indx] += 1
		}
	}

	total_steps := 0

	to_decrement := 1
	for indx, count := range color_counts {
		// r
		if indx == 0 {
			total_steps += 6 * count
		} else {
			if count > 0 {
				total_steps += (6 - to_decrement) + ((count - 1) * 6)
				to_decrement = 1
			} else {
				to_decrement += 1
			}
		}
	}

	fmt.Println("total steps taken: " + fmt.Sprintf("%d", total_steps))
}
