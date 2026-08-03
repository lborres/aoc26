package locksmith

import (
	"log"
	"strconv"
	"strings"
)

type Instruction struct {
	Turn  string
	Steps int
}

func parse(input string) ([]Instruction, error) {
	tokens := strings.Fields(strings.ReplaceAll(input, ",", " "))
	res := make([]Instruction, 0, len(tokens))

	for _, token := range tokens {
		direction := token[:1]
		steps, err := strconv.Atoi(token[1:])
		if err != nil {
			return nil, err
		}

		res = append(res, Instruction{Turn: direction, Steps: steps})
	}
	return res, nil
}

func traverse(instruction Instruction, current int) int {
	var res int
	if instruction.Turn == "L" {
		res = current - instruction.Steps
	} else {
		res = current + instruction.Steps
	}

	if res < 0 {
		res = ((res % 100) + 100) % 100
	} else if res >= 100 {
		res = res % 100
	}

	log.Println("traverse res", res)
	return res
}

func Unlock(input string) int {
	var current int = 50
	var password int
	instructions, err := parse(input)
	if err != nil {
		log.Fatalf("error parsing instructions")
	}

	log.Println(instructions)

	for _, instruction := range instructions {
		current = traverse(instruction, current)

		// NOTE: Part 01 answer
		if current == 0 {
			password += 1
		}
		log.Printf("res = %d\n", password)
	}

	return password
}
