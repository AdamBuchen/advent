package main

import "fmt"

var day2Input string = `ryoogvrrgrygvryorrvvyvrogrovvvvvooooggyoorvyrygvyyooggrroororyrorrryooyyvvrovgvyogyvvrvoyorvvrygoryorogoyoyvoogrrrrgyrrorogrovorvoorvoooyggoyrrorovgorgvyyrooyrovyvgggyyooggorrrooorryvyyororrryovrooyrorvooogvyvorygvryyyrrygyrvorogrogorooogvyvyoryvvvryyrvoovvoyrrgrryyyoorrooyoryovoogryvoyrrorgyvoyvoogovoyvroooyyrooyyrrooooryyyvoyryorrgrrrryrrroorgrorryyrovorvgroogogovvovoyogyoyvyvrovgyyovyoogorovovorrogyorrogrvryrvogvyyrgvgrrvgvggoyryrovyroovrroyorgooovroyvgggrrvvvrggorvygogovygrrgogroyygooooyvvggyovorgyovrryrgrrroooyrggovroroorrooyrororrvgogoogyrgoovyrorogroovovoogorgyyyrvooyrgrogooyrvgrvyvrvorogoroogyrroyvrovyoyvyoryorvooorgorvgroryoorvgogyvogrovvovoyovooyoovroyyorrorrrrororvrorrrvoooooyyrrrrvrvrrgrvroovgvrovgooyvoororoovgrvyrgrgryyyvvvrovyoooogroooyvoorrygryrvrrvgvvvryrgorgrooogoyoyoovvyrogygyrvrvrygorogroovovorvyoovgrvgogovryvoogoyogovvrogorroorvyrrvggggogyvvyvvoorrorrvooovyvogggggyyroorgoovrvrvorrryvoooyrrgorovyrvgyyooyrooyrvgvyyyrorvvoryroryrgooooororyyroooyoryryrroyoryyg`

var distances map[string]map[string]int = make(map[string]map[string]int)

func calculateDay2Result() {

	// Hardcoded distance lookup table from any letter to any other letter - hacky but efficient, no loops
	distances["r"] = map[string]int{"r": 6, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}
	distances["o"] = map[string]int{"r": 5, "o": 6, "y": 1, "g": 2, "b": 3, "v": 4}
	distances["y"] = map[string]int{"r": 4, "o": 5, "y": 6, "g": 1, "b": 2, "v": 3}
	distances["g"] = map[string]int{"r": 3, "o": 4, "y": 5, "g": 6, "b": 1, "v": 2}
	distances["b"] = map[string]int{"r": 2, "o": 3, "y": 4, "g": 5, "b": 6, "v": 1}
	distances["v"] = map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}

	day2InputLen := len(day2Input)
	totalNumMoves := 0

	if len(day2Input) <= 0 {
		return
	}

	//First, the amount of steps it takes to get to our initial place
	firstChar := string(day2Input[0])
	var initialDistance int
	var distanceOk bool
	if initialDistance, distanceOk = distances["r"][firstChar]; !distanceOk {
		panic(0)
	}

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
		var distance int
		var ok bool
		if distance, ok = distances[char][nextChar]; !ok {
			fmt.Println("cound not find a distance!")
			fmt.Printf("%s | %s\n", char, nextChar)
			panic(0)
		}

		//fmt.Printf("Distance from %s to %s is %d\n", char, nextChar, distance)
		totalNumMoves = totalNumMoves + distance
		//fmt.Printf("New distance is %d\n", totalNumMoves)
	}

	fmt.Println(totalNumMoves)
}
