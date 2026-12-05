package main

import (
	"fmt"
	"strings"
	"strconv"
	"os"
	"regexp"
	"maps"
)

type Button interface {
	apply(num int) int
}

type IdentityButton struct {}

func (btn IdentityButton) apply(num int) int {
	return num
}


type AppendButton struct {
	addend int
}

func (btn AppendButton) apply(num int) int {
	if num > 999 {
		return num
	}
	return num * 10 + btn.addend
}


type MultiplyButton struct {
	factor int
}

func (btn MultiplyButton) apply(num int) int {
	if num * btn.factor > 9999 {
		return num
	}
	return num * btn.factor
}


type DivideButton struct {
	divisor int
}

func (btn DivideButton) apply(num int) int {
	return num / btn.divisor
}


type ReplaceButton struct {
	from, to int
}

func (btn ReplaceButton) apply(num int) int {
	to_replace := strconv.Itoa(btn.from)
	replace_with := strconv.Itoa(btn.to)
	str := strconv.Itoa(num)
	str = strings.Replace(str, to_replace, replace_with, -1)
	i, _ := strconv.Atoi(str) // guaranteed to be an integer
	return i
}


type OctalButton struct {}

func (btn OctalButton) apply(num int) int {
	oct_str := strconv.FormatInt(int64(num), 8)
	i, _ := strconv.Atoi(oct_str) // guaranteed to be an integer
	if i > 9999 {
		return num
	}
	return i
}


type BackspaceButton struct {}

func (btn BackspaceButton) apply(num int) int {
	return num / 10
}


func parse_button(str string) Button {
	if matched, _ := regexp.MatchString("\\[[0-9]\\]", str); matched {
		digit, _ := strconv.Atoi(string(str[1]))
		return AppendButton{digit}
	} else if matched, _ := regexp.MatchString("\\[\\*[0-9]\\]", str); matched {
		digit, _ := strconv.Atoi(string(str[2]))
		return MultiplyButton{digit}
	} else if matched, _ := regexp.MatchString("\\[/[0-9]\\]", str); matched {
		digit, _ := strconv.Atoi(string(str[2]))
		return DivideButton{digit}
	} else if matched, _ := regexp.MatchString("\\[[0-9]->[0-9]\\]", str); matched {
		digit_from, _ := strconv.Atoi(string(str[1]))
		digit_to, _ := strconv.Atoi(string(str[4]))
		return ReplaceButton{digit_from, digit_to}
	} else if matched, _ := regexp.MatchString("\\[oct\\]", str); matched {
		return OctalButton{}
	} else if matched, _ := regexp.MatchString("\\[bksp\\]", str); matched {
		return BackspaceButton{}
	} else {
		return nil
	}
}

func main() {
	data, _ := os.ReadFile("input.txt")
	input := string(data)

	button_strs := strings.Split(input, " ")
	
	buttons := make([]Button, len(button_strs))
	for i, button_str := range button_strs {
		button := parse_button(button_str)
		if button == nil {
			fmt.Println("Could not parse button:", button_str)
		}

		buttons[i] = button
	}

	// This is equivalent to a breadth-first search of a directed graph
	// with vertices being integers and the edges being pressing a button
	// I could turn it to an actual BFS, but this implementation was my first thought on how to solve it,
	// and I don't want to code in Go anymore if I don't have to.

	found_ints := map[int]bool{}
	found_ints[0] = true // 0 is where the time starts

	depth := 0

	for {
		prev_found := maps.Clone(found_ints)

		for _, button := range buttons {
			for i := range prev_found {
				found := button.apply(i)
				found_ints[found] = true
			}
		}

		depth += 1

		if depth == 3 {
			total := 0
			for i := range found_ints {
				total += i
			}

			fmt.Println("Part 1:", total)
		}
		
		// if this iteration doesnt add any new numbers, then that's all possible numbers
		if maps.Equal(prev_found, found_ints) {
			break
		}
	}
	
	total := 0
	for i := range found_ints {
		total += i
	}

	fmt.Println("Part 2:", total)
}
