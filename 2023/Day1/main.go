package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"unicode"
)

type TrieNode struct {
	next map[rune]*TrieNode
	val  int
}

func buildNumTrie() *TrieNode {
	numbers := []string{"one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}

	trie := &TrieNode{next: make(map[rune]*TrieNode)}

	for i, num := range numbers {
		d := trie

		for _, c := range num {
			if d.next[c] == nil {
				d.next[c] = &TrieNode{next: make(map[rune]*TrieNode)}
			}
			d = d.next[c]

		}

		d.val = i + 1

	}

	return trie

}

// os.Open() just gives us a doorway to the file
// file.Read() pulls bytes from the file into memory, we need to create a struct to store these bytes

func part2() {
	// there are some spelled out letters that also count
	// redo find first and last digit and put them together
	// i can keep a trie of all numbers
	// for each pointer when i advance it i can move deeper into the trie if it exists
	// for each pointer i also need to keep a num_str value which represents the current collection of string, if next char dosent exist in the trie i can reset num_str
	// when i find a end of word i can take that as the number and find its corresponding value in a hashmap
	// can assign the first number we find to firstDigit and keep updating last digit as we go along

	//chatgpt improvement we can make the end of the trie store the actual value

	file, err := os.Open("2023day1input.txt")
	if err != nil {
		fmt.Println("Error opening file: ", err)
		return
	}

	defer file.Close()

	res := 0

	numTrie := buildNumTrie()
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		firstDigit := -1
		lastDigit := -1

		for i := 0; i < len(line); i++ {
			ch := rune(line[i])

			if ch >= '0' && ch <= '9' {
				d := int(ch - '0')
				if firstDigit == -1 {
					firstDigit = d
				}
				lastDigit = d
				continue
			}

			e := numTrie
			for j := i; j < len(line); j++ {
				c := rune(line[j])

				if e.next[c] == nil {
					break
				}
				e = e.next[c]

				if e.val != 0 {
					if firstDigit == -1 {
						firstDigit = e.val
					}
					lastDigit = e.val
				}
			}
		}

		if firstDigit != -1 && lastDigit != -1 {
			num := firstDigit*10 + lastDigit
			res += num
		}

	}

	fmt.Println(res)

}

func part1() {
	file, err := os.Open("2023day1input.txt")
	if err != nil {
		fmt.Println("Error reading file: ", err)
	}

	defer file.Close()

	res := 0

	scanner := bufio.NewScanner(file) // by default scanner.scan splits it into line tokens
	for scanner.Scan() {
		line := scanner.Text() //get text version of each token

		left, right := 0, len(line)-1 //set two pointers start and end of the line

		for left < right {
			has_moved := false

			if !unicode.IsDigit(rune(line[left])) {
				left++
				has_moved = true
			}

			if !unicode.IsDigit(rune(line[right])) {
				right--
				has_moved = true
			}

			if has_moved == false { //if both havent moved after an iteration we found our bois
				break
			}

		} //after this loop both left and right should be at  the first and last digit or the loop ended because theres no digit

		if !unicode.IsDigit(rune(line[left])) || !unicode.IsDigit(rune(line[right])) {
			continue //skip this line
		}

		num_string := string([]byte{line[left], line[right]})

		num, _ := strconv.Atoi(num_string)

		res += num

	}

	fmt.Println(res)

}

// for each line, we need to combine the first and last digit to form a single two digit number

// we then need to sum all the numbers together to get the value
// use unicode.IsDigit() to check if it is a number
func main() {
	part2()

}
