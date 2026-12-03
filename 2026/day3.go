package main

import (
	"bufio"
	"fmt"
	"strings"
)

var day3InputArr = make([][]bool, 0)

func init() {
	scanner := bufio.NewScanner(strings.NewReader(day3Input))
	for scanner.Scan() {
		line := scanner.Text()
		lineArr := make([]bool, 0)
		for _, rawChar := range line {
			isMarked := false
			char := string(rawChar)
			if char != "." && char != "#" {
				fmt.Printf("unexpected character found: %s\n", char)
				continue
			}

			if char == "#" {
				isMarked = true
			}
			lineArr = append(lineArr, isMarked)
		}
		day3InputArr = append(day3InputArr, lineArr)
	}
}

func calculateDay3Part1Result() {

	arrLen := len(day3InputArr)
	fmt.Printf("Top level length: %d\n", arrLen)
	totalBoxesFound := 0

	for rowIdx, row := range day3InputArr {
		//rowLen := len(row)
		//fmt.Printf("Row len: %d\n", rowLen)
		for colIdx, val := range row {

			if !val { //False at the upper-left origin, we can just skip this
				continue
			}

			numBoxesAtOrigin := calculateNumberOfTotalSquaresFromOriginPoint(rowIdx, colIdx)
			totalBoxesFound = totalBoxesFound + numBoxesAtOrigin

		}
	}

	fmt.Printf("Total boxes found: %d\n", totalBoxesFound)

}

func calculateNumberOfTotalSquaresFromOriginPoint(upperLeftRow, upperLeftCol int) int {

	totalNumSquaresFound := 0
	startingDistance := 1

	maxRowIdx := len(day3InputArr) - 1
	maxColIdx := len(day3InputArr[upperLeftRow]) - 1

	currentDistance := startingDistance
	for {
		// break conditions: x + currentDistance puts us past the last char or y + currentDistance puts us past the last row

		upperRightRow := upperLeftRow
		upperRightCol := upperLeftCol + currentDistance

		lowerLeftRow := upperLeftRow + currentDistance
		lowerLeftCol := upperLeftCol

		lowerRightRow := upperLeftRow + currentDistance
		lowerRightCol := upperLeftCol + currentDistance

		if lowerRightRow > maxRowIdx || lowerRightCol > maxColIdx {
			//fmt.Printf("indexes too big, breaking: %d, %d\n", lowerRightRow, lowerRightCol)
			break
		}

		if day3InputArr[upperLeftRow][upperLeftCol] && day3InputArr[upperRightRow][upperRightCol] &&
			day3InputArr[lowerLeftRow][lowerLeftCol] && day3InputArr[lowerRightRow][lowerRightCol] {
			fmt.Printf("Box found. Origin: %d, %d. Size: %d\n", upperLeftRow, upperLeftCol, currentDistance)
			totalNumSquaresFound++
		}

		currentDistance++
	}

	return totalNumSquaresFound
}
