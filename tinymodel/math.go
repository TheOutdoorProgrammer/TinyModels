package tinymodel

import (
	"fmt"
	"math"
)

func decodeFloat64(rows BinaryArray) (float64, error) {
	var bits uint64
	for rowIndex, row := range rows {
		for bitIndex, bit := range row {
			if bit > 1 {
				return 0, fmt.Errorf("row %d, bit %d: expected 0 or 1, got %d", rowIndex, bitIndex, bit)
			}
			bits = (bits << 1) | uint64(bit)
		}
	}

	return math.Float64frombits(bits), nil
}
