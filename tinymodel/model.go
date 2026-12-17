package tinymodel

import (
	encodingv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
)

type Model map[string]*Parameter

type serializedParameter struct {
	Human  float64
	Binary BinaryArray
}

type serializedModel map[string]serializedParameter

func (m Model) marshal() ([]byte, error) {

	serializedM := make(serializedModel, len(m))
	for i, oldM := range m {
		if oldM == nil {
			return nil, fmt.Errorf("Nil parameter in saveWeights")
		}
		human, binary := oldM.GetParameter()
		serializedM[i] = serializedParameter{
			Human:  human,
			Binary: binary,
		}
	}

	b, err := json.Marshal(serializedM, jsontext.Multiline(true), encodingv1.FormatByteArrayAsArray(true))
	if err != nil {
		return nil, err
	}

	return b, nil
}

func unmarshal(modelBytes []byte) (Model, error) {

	var serializedM serializedModel
	err := json.Unmarshal(modelBytes, &serializedM, jsontext.Multiline(true), encodingv1.FormatByteArrayAsArray(true))
	if err != nil {
		return nil, err
	}

	m := make(Model, len(serializedM))
	for i, serializedP := range serializedM {
		m[i] = &Parameter{}
		newB := serializedP.Binary[:]
		err = m[i].UpdateParameter(newB)
		if err != nil {
			return nil, err
		}

	}

	return m, nil
}

func LoadModel(modelName ModelName) (Model, error) {
	f := filepath.Join("models", string(modelName), "model.json")
	modelBytes, err := os.ReadFile(f)
	if err != nil {
		return nil, err
	}

	model, err := unmarshal(modelBytes)
	if err != nil {
		return nil, err
	}

	return model, nil
}
