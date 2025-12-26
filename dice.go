package main

import (
	"math/rand/v2"
)

func roll_dice(dice_type int, dice_quantity int) int8 {
	var total int8 = 0
	var rolls = 0
	for rolls < dice_quantity {
		total += int8(rand.IntN(dice_type))
		rolls += 1
	}

	return total
}
