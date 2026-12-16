package counts

import "github.com/TheOutdoorProgrammer/TinyModels/tinymodel"

func Train() error {
	trainingOptions := tinymodel.TrainingOptions{
		Steps: 10,
		Parameters: map[string]*tinymodel.Parameter{
			"weight": {},
			"bias":   {},
		},
		TrainingFunc: func(p map[string]*tinymodel.Parameter) error {
			err := trainModel(p["weight"], p["bias"])
			if err != nil {
				return err
			}
			return nil
		},
		ModelDir: "models/counts",
	}

	err := tinymodel.Train(trainingOptions)
	if err != nil {
		return err
	}
	return nil
}
