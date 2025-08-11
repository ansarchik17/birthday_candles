package main

import "fmt"

func main() {
	fmt.Println(BlowsNeeded("1321"))
}

func BlowsNeeded(s string) int {
	candles := make([]int, len(s))
	for i, ch := range s {
		candles[i] = int(ch - '0')
	}

	blows := 0
	pos := 0

	for pos < len(candles) {
		if candles[pos] == 0 {
			pos++
			continue
		}

		blows++
		for i := pos; i < pos+3 && i < len(candles); i++ {
			if candles[i] > 0 {
				candles[i]--
			}
		}
	}

	return blows
}
