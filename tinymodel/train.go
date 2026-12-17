package tinymodel

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ModelName string

type TrainingOptions struct {
	Steps        int
	TrainingFunc TrainingStep
	Parameters   map[string]*Parameter
	ModelName    ModelName
}

type TrainingStep func(map[string]*Parameter) error

func Train(t TrainingOptions) error {

	if t.TrainingFunc == nil {
		return fmt.Errorf("Training function not provided")
	}

	if t.Steps <= 0 {
		return fmt.Errorf("Training steps must be positive")
	}

	if t.ModelName == "" {
		return fmt.Errorf("Model cannot be empty")
	}

	var nilParams []string
	for i, p := range t.Parameters {
		if p == nil {
			nilParams = append(nilParams, fmt.Sprintf("Training options parameter at index %s is nil", i))
		}
	}
	if len(nilParams) > 0 {
		return errors.New(strings.Join(nilParams, "\n"))
	}

	for i := 0; i < t.Steps; i++ {
		err := t.TrainingFunc(t.Parameters)
		if err != nil {
			return err
		}
	}

	err := saveWeights(t.ModelName, t.Parameters)
	if err != nil {
		return err
	}

	return nil

}

func saveWeights(model ModelName, m Model) error {

	saveableModel, err := m.marshal()
	if err != nil {
		return err
	}

	f := filepath.Join("models", string(model), "model.json")
	err = os.WriteFile(f, saveableModel, 0644)
	if err != nil {
		return err
	}

	return nil

}
