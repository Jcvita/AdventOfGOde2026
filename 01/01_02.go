package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
)

func strbytes_to_int(bytes []byte) (int, error) {
	num, err := strconv.Atoi(string(bytes))
	if err != nil {
		fmt.Println(string(bytes))
		return 0, errors.New("Failed to convert string to num")
	}

	return num, nil
}

func intlines(data []byte) ([]int, error) {
	lines := []int{}
	linebuf := []byte{}

	for _, currbyte := range data {
		if currbyte != '\n' {
			linebuf = append(linebuf, currbyte)
		} else {
			if len(linebuf) == 0 {
				continue
			}
			num, err := strbytes_to_int(linebuf)
			if err != nil {
				return []int{}, err
			}
			lines = append(lines, num)
			linebuf = []byte{}
		}
	}
	if len(linebuf) != 0 {
		num, err := strbytes_to_int(linebuf)
		if err != nil {
			return []int{}, err
		}
		lines = append(lines, num)
	}
	return lines, nil
}

type Idcount struct {
	id    int
	count int
}

func product_of_top_3(counts map[int]int) int {
	var top_id_1 Idcount
	var top_id_2 Idcount
	var top_id_3 Idcount

	for key, val := range counts {
		if val > top_id_3.count {
			top_id_3 = Idcount{key, val}
		}
		if top_id_3.count > top_id_2.count {
			temp := top_id_2
			top_id_2 = top_id_3
			top_id_3 = temp
		}
		if top_id_2.count > top_id_1.count {
			temp := top_id_1
			top_id_1 = top_id_2
			top_id_2 = temp
		}
	}

	return top_id_1.id * top_id_2.id * top_id_3.id
}

func product_of_bottom_3(counts map[int]int) int {
	bottom_id_1 := Idcount{0, math.MaxInt}
	bottom_id_2 := Idcount{0, math.MaxInt}
	bottom_id_3 := Idcount{0, math.MaxInt}

	for key, val := range counts {
		if val < bottom_id_3.count {
			bottom_id_3 = Idcount{key, val}
		}
		if bottom_id_3.count < bottom_id_2.count {
			temp := bottom_id_2
			bottom_id_2 = bottom_id_3
			bottom_id_3 = temp
		}
		if bottom_id_2.count < bottom_id_1.count {
			temp := bottom_id_1
			bottom_id_1 = bottom_id_2
			bottom_id_2 = temp
		}
	}

	return bottom_id_1.id * bottom_id_2.id * bottom_id_3.id
}

// each line in input.txt is a number. multiply the 3 most common numbers of input.txt
func main() {
	data, err := os.ReadFile("input.txt")

	if err != nil {
		fmt.Println(err)
		return
	}

	nums, err := intlines(data)
	if err != nil {
		fmt.Println(err)
		return
	}

	// fmt.Println(nums)

	counts := make(map[int]int)

	for _, num := range nums {
		counts[num] += 1
	}

	// fmt.Println(counts)

	fmt.Println("Product of top 3 ids:", product_of_top_3(counts))
	fmt.Println("Product of bottom 3 ids:", product_of_bottom_3(counts))
}
