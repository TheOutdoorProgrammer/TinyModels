package counts

import (
	"fmt"
	"math"
	"strconv"

	"github.com/TheOutdoorProgrammer/TinyModels/tinymodel"
)

func Run(prompt ...string) (string, error) {
	if len(prompt) != 2 {
		return "", fmt.Errorf("This model expects two inputs, first is the starting number, second is how far to count ahead.")
	}

	model, err := tinymodel.LoadModel(ModelName)
	if err != nil {
		return "", err
	}

	w := model["weight"]
	if err := w.EnsureNotNil("weight"); err != nil {
		return "", err
	}

	b := model["bias"]
	if err := b.EnsureNotNil("bias"); err != nil {
		return "", err
	}

	weight, _ := w.GetParameter()
	bias, _ := b.GetParameter()

	starting, err := strconv.Atoi(prompt[0])
	if err != nil {
		return "", err
	}

	ahead, err := strconv.Atoi(prompt[1])
	if err != nil {
		return "", err
	}
	if ahead < 0 {
		return "", fmt.Errorf("cannot count ahead with a negative number")
	}

	n := float64(starting)
	for range ahead {
		n = math.Round(weight*n + bias)
	}

	return fmt.Sprintf("%.0f", n), nil
}
