package tinymodel

import (
	encodingv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type TrainingOptions struct {
	Steps        int
	TrainingFunc TrainingStep
	Parameters   map[string]*Parameter
	ModelDir     string
}

type TrainingStep func(map[string]*Parameter) error

func Train(t TrainingOptions) error {

	if t.TrainingFunc == nil {
		return fmt.Errorf("Training function not provided")
	}

	if t.Steps <= 0 {
		return fmt.Errorf("Training steps must be positive")
	}

	if t.ModelDir == "" {
		return fmt.Errorf("Model dir cannot be empty")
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

	err := saveWeights(t.ModelDir, t.Parameters)
	if err != nil {
		return err
	}

	return nil

}

func saveWeights(location string, p map[string]*Parameter) error {

	type SaveableParameter struct {
		Human  float64
		Binary BinaryArray
	}

	type SaveableModel map[string]SaveableParameter

	saveableModel := make(SaveableModel, len(p))
	for i, oldP := range p {
		if oldP == nil {
			return fmt.Errorf("Nil parameter in saveWeights")
		}
		human, binary := oldP.GetParameter()
		saveableModel[i] = SaveableParameter{
			Human:  human,
			Binary: binary,
		}
	}

	b, err := json.Marshal(saveableModel, jsontext.Multiline(true), encodingv1.FormatByteArrayAsArray(true))
	if err != nil {
		return err
	}

	f := filepath.Join(location, "model.json")
	err = os.WriteFile(f, b, 0644)
	if err != nil {
		return err
	}

	return nil

}
