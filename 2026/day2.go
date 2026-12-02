package main

import (
	"fmt"
	"strings"
)

var day2Input string = `ryoogvrrgrygvryorrvvyvrogrovvvvvooooggyoorvyrygvyyooggrroororyrorrryooyyvvrovgvyogyvvrvoyorvvrygoryorogoyoyvoogrrrrgyrrorogrovorvoorvoooyggoyrrorovgorgvyyrooyrovyvgggyyooggorrrooorryvyyororrryovrooyrorvooogvyvorygvryyyrrygyrvorogrogorooogvyvyoryvvvryyrvoovvoyrrgrryyyoorrooyoryovoogryvoyrrorgyvoyvoogovoyvroooyyrooyyrrooooryyyvoyryorrgrrrryrrroorgrorryyrovorvgroogogovvovoyogyoyvyvrovgyyovyoogorovovorrogyorrogrvryrvogvyyrgvgrrvgvggoyryrovyroovrroyorgooovroyvgggrrvvvrggorvygogovygrrgogroyygooooyvvggyovorgyovrryrgrrroooyrggovroroorrooyrororrvgogoogyrgoovyrorogroovovoogorgyyyrvooyrgrogooyrvgrvyvrvorogoroogyrroyvrovyoyvyoryorvooorgorvgroryoorvgogyvogrovvovoyovooyoovroyyorrorrrrororvrorrrvoooooyyrrrrvrvrrgrvroovgvrovgooyvoororoovgrvyrgrgryyyvvvrovyoooogroooyvoorrygryrvrrvgvvvryrgorgrooogoyoyoovvyrogygyrvrvrygorogroovovorvyoovgrvgogovryvoogoyogovvrogorroorvyrrvggggogyvvyvvoorrorrvooovyvogggggyyroorgoovrvrvorrryvoooyrrgorovyrvgyyooyrooyrvgvyyyrorvvoryroryrgooooororyyroooyoryryrroyoryyg`

var distances map[string]map[string]int = make(map[string]map[string]int)

func init() {
	// Hardcoded distance lookup table from any letter to any other letter - hacky but efficient, no loops
	distances["r"] = map[string]int{"r": 6, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}
	distances["o"] = map[string]int{"r": 5, "o": 6, "y": 1, "g": 2, "b": 3, "v": 4}
	distances["y"] = map[string]int{"r": 4, "o": 5, "y": 6, "g": 1, "b": 2, "v": 3}
	distances["g"] = map[string]int{"r": 3, "o": 4, "y": 5, "g": 6, "b": 1, "v": 2}
	distances["b"] = map[string]int{"r": 2, "o": 3, "y": 4, "g": 5, "b": 6, "v": 1}
	distances["v"] = map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}
}

func calculateDay2Result() {
	calculateDay2Part1Result()
	calculateDay2Part2Result()
}

func calculateDay2Part1Result() {

	day2InputLen := len(day2Input)
	totalNumMoves := 0

	if len(day2Input) <= 0 {
		return
	}

	//First, the amount of steps it takes to get to our initial place
	firstChar := string(day2Input[0])
	initialDistance := calculateDistance("r", firstChar)

	fmt.Printf("Initial distance to get to starting point: %d\n", initialDistance)
	totalNumMoves = totalNumMoves + initialDistance

	for idx, rawChar := range day2Input {
		char := string(rawChar)
		nextIdx := idx + 1
		if nextIdx >= day2InputLen {
			fmt.Println("no next char")
			break //We're done, don't overflow
		}
		nextChar := string(day2Input[nextIdx])
		distance := calculateDistance(char, nextChar)

		//fmt.Printf("Distance from %s to %s is %d\n", char, nextChar, distance)
		totalNumMoves = totalNumMoves + distance
		//fmt.Printf("New distance is %d\n", totalNumMoves)
	}

	fmt.Printf("Total Num Moves: %d\n", totalNumMoves)
}

func calculateDay2Part2Result() {

	totalNumMoves := 0
	reorderedChars := make([]string, 0)
	initialChar := "r"

	if len(day2Input) <= 0 {
		return
	}

	// Build up map counting how many of each letter we have
	countAvailableByChar := make(map[string]int, 0)
	for k := range distances {
		countAvailableByChar[k] = 0
	}
	for _, rawChar := range day2Input {
		char := string(rawChar)
		if _, charOk := countAvailableByChar[char]; !charOk {
			fmt.Printf("unknown char: %s\n", char)
			panic(0)
		}
		countAvailableByChar[char]++
	}

	// Now we start at a red waypoint. Calculate the furthest distance / available letter, then decrement it
	currentChar := initialChar
	for {
		furthestChar, furthestDistance := getFurthestAvailableLetterAndDistance(currentChar, countAvailableByChar)
		if furthestChar == "" || furthestDistance == 0 {
			//fmt.Println("No more results found. Ending")
			break
		}
		//fmt.Printf("Current char: %s | Furthest Char: %s | Distance: %d\n", currentChar, furthestChar, furthestDistance)
		reorderedChars = append(reorderedChars, furthestChar)
		totalNumMoves = totalNumMoves + furthestDistance
		countAvailableByChar[furthestChar]--
		currentChar = furthestChar
	}

	newPath := strings.Join(reorderedChars, "")

	fmt.Printf("New Path: %s\n", newPath)
	fmt.Printf("Total Distance: %d\n", totalNumMoves)

}

func getFurthestAvailableLetterAndDistance(currentChar string, countAvailableByChar map[string]int) (string, int) {
	maxDistance := 0
	furthestChar := ""

	for char := range distances {
		if _, availableOk := countAvailableByChar[char]; !availableOk {
			panic("unavabile char to match")
		}
		if countAvailableByChar[char] <= 0 {
			continue
		}

		distance := calculateDistance(currentChar, char)
		if distance > maxDistance {
			maxDistance = distance
			furthestChar = char
		}
	}

	return furthestChar, maxDistance
}

func calculateDistance(firstChar, nextChar string) int {

	if distance, distanceOk := distances[firstChar][nextChar]; distanceOk {
		return distance
	}

	fmt.Printf("could not find distance for %s %s\n", firstChar, nextChar)
	panic(0)
}
