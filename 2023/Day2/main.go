package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

//each line is a "game"

// each game has subsets of cubes

// we need to find games that are possible with only 12 red cubes, 13 green cubes and 14 blue cubes

//sum up all the ids of possible games to get the answer

func part1() int {

	file, err := os.Open("2023day2input.txt")
	if err != nil {
		fmt.Println("Error reading file!, ", err)
		return -1
	}

	defer file.Close()

	res := 0

	scanner := bufio.NewScanner(file)
	limit := map[string]int{
		"red":   12,
		"green": 13,
		"blue":  14,
	}

	for scanner.Scan() { //while there is still more lines to scan
		line := scanner.Text()
		invalid := false

		key_val := strings.Split(line, ":")
		idx := key_val[0]
		val := key_val[1]

		reveals := strings.Split(val, ";") //get all subsets

		for _, reveal := range reveals {
			pulls := strings.Split(reveal, ",")
			for _, subset := range pulls {
				parts := strings.Fields(subset) // Fields splits a string on any amount of whitespace and returns only text
				count, _ := strconv.Atoi(parts[0])
				color := parts[1]

				if count > limit[color] {
					invalid = true
					break
				}

			}

		}
		if invalid {
			continue //skip this line
		}

		parts := strings.Split(idx, " ")

		idx_val, _ := strconv.Atoi(parts[1])

		res += idx_val

	}

	return res

}

// what is the fewest number of cubes each color that can make the game possible

// we just need to find the highest count for each color

// power of a set of cubes is equal to numbers of red green blue multiplied together

// we sum all the powers and thats it

func part2() int {

	file, err := os.Open("2023day2input.txt")
	if err != nil {
		fmt.Println("Error reading file", err)
		return -1
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	res := 0

	for scanner.Scan() {
		max_values := map[string]int{
			"red":   0,
			"blue":  0,
			"green": 0,
		}
		line := scanner.Text()

		key_val := strings.Split(line, ":")

		reveals := strings.Split(key_val[1], ";")
		for _, reveal := range reveals {
			pulls := strings.Split(reveal, ",")
			for _, subset := range pulls {
				parts := strings.Fields(subset)

				count_str := parts[0]
				color := parts[1]

				count, _ := strconv.Atoi(count_str)

				if count > max_values[color] {
					max_values[color] = count
				}

			}

		}

		tmp := 1

		for _, cnt := range max_values {
			tmp *= cnt
		}

		res += tmp

	}
	return res

}

func main() {

	fmt.Println(part2())

}
