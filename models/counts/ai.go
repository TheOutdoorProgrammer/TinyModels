package counts

import (
	"math"

	"github.com/TheOutdoorProgrammer/TinyModels/tinymodel"
)

func trainModel(weight, bias *tinymodel.Parameter) error {
	currentWeight, _ := weight.GetParameter()
	currentBias, _ := bias.GetParameter()

	inputs := [...]float64{-2, -1, 0, 1, 2}
	const learningRate = 0.2

	var weightGradient, biasGradient float64
	for _, input := range inputs {
		target := input + 1
		prediction := currentWeight*input + currentBias
		predictionError := prediction - target

		weightGradient += 2 * predictionError * input
		biasGradient += 2 * predictionError
	}

	stepSize := learningRate / float64(len(inputs))
	nextWeight := currentWeight - stepSize*weightGradient
	nextBias := currentBias - stepSize*biasGradient

	if err := weight.UpdateParameter(float64Rows(nextWeight)); err != nil {
		return err
	}
	return bias.UpdateParameter(float64Rows(nextBias))
}

func float64Rows(value float64) tinymodel.BinarySlice {
	bits := math.Float64bits(value)
	rows := make(tinymodel.BinarySlice, 8)

	for row := range rows {
		for col := range rows[row] {
			rows[row][col] = byte(bits >> 63)
			bits <<= 1
		}
	}

	return rows
}
