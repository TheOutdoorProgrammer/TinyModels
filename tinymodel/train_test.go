package tinymodel_test

import (
	"fmt"
	"testing"

	"github.com/TheOutdoorProgrammer/TinyModels/tinymodel"
	"github.com/stretchr/testify/require"
)

func TestEnsureTrainingOptionsContainsOnlyValidOptions(t *testing.T) {

	type Sut struct {
		caseName string
		options  tinymodel.TrainingOptions
		wantErr  []string
	}

	suts := []Sut{
		{
			caseName: "Everything is good",
			options: tinymodel.TrainingOptions{
				Steps:        1,
				TrainingFunc: func(p map[string]*tinymodel.Parameter) error { return nil },
				Parameters:   map[string]*tinymodel.Parameter{},
				ModelName:    "./",
			},
			wantErr: nil,
		},
		{
			caseName: "Steps are negative",
			options: tinymodel.TrainingOptions{
				Steps:        -5,
				TrainingFunc: func(p map[string]*tinymodel.Parameter) error { return nil },
				Parameters:   map[string]*tinymodel.Parameter{},
				ModelName:    "./",
			},
			wantErr: []string{"Training steps must be positive"},
		},
		{
			caseName: "Steps are zero",
			options: tinymodel.TrainingOptions{
				Steps:        0,
				TrainingFunc: func(p map[string]*tinymodel.Parameter) error { return nil },
				Parameters:   map[string]*tinymodel.Parameter{},
				ModelName:    "./",
			},
			wantErr: []string{"Training steps must be positive"},
		},
		{
			caseName: "Training func is nil",
			options: tinymodel.TrainingOptions{
				Steps:        1,
				TrainingFunc: nil,
				Parameters:   map[string]*tinymodel.Parameter{},
				ModelName:    "./",
			},
			wantErr: []string{"Training function not provided"},
		},
		{
			caseName: "nil parameter",
			options: tinymodel.TrainingOptions{
				Steps:        1,
				TrainingFunc: func(p map[string]*tinymodel.Parameter) error { return nil },
				Parameters:   map[string]*tinymodel.Parameter{"test": nil},
				ModelName:    "./",
			},
			wantErr: []string{"index test is nil"},
		},
		{
			caseName: "multiple nil caught",
			options: tinymodel.TrainingOptions{
				Steps:        1,
				TrainingFunc: func(p map[string]*tinymodel.Parameter) error { return nil },
				Parameters:   map[string]*tinymodel.Parameter{"test1": {}, "test2": nil, "test3": nil},
				ModelName:    "./",
			},
			wantErr: []string{"index test2 is nil", "index test3 is nil"},
		},
		{
			caseName: "empty model dir",
			options: tinymodel.TrainingOptions{
				Steps:        1,
				TrainingFunc: func(p map[string]*tinymodel.Parameter) error { return nil },
				Parameters:   map[string]*tinymodel.Parameter{"test1": {}, "test2": nil, "test3": nil},
			},
			wantErr: []string{"Model dir cannot be empty"},
		},
	}

	for _, sut := range suts {
		t.Run(sut.caseName, func(t2 *testing.T) {
			err := tinymodel.Train(sut.options)
			if len(sut.wantErr) == 0 {
				require.NoError(t2, err)
			} else {
				for _, e := range sut.wantErr {
					require.ErrorContains(t2, err, e)
				}
			}
		})
	}
}

func TestEnsureSteps(t *testing.T) {

	type Sut struct {
		caseName  string
		options   tinymodel.TrainingOptions
		wantErr   string
		wantCalls int
	}

	calls := 0

	suts := []Sut{
		{
			caseName: "3 calls",
			options: tinymodel.TrainingOptions{
				Steps: 3,
				TrainingFunc: func(p map[string]*tinymodel.Parameter) error {
					calls++
					return nil
				},
				Parameters: map[string]*tinymodel.Parameter{},
				ModelName:  "./",
			},
			wantErr:   "",
			wantCalls: 3,
		},
		{
			caseName: "3 calls with error",
			options: tinymodel.TrainingOptions{
				Steps: 3,
				TrainingFunc: func(p map[string]*tinymodel.Parameter) error {
					calls++
					if calls == 2 {
						return fmt.Errorf("this is an error")
					}
					return nil
				},
				Parameters: map[string]*tinymodel.Parameter{},
				ModelName:  "./",
			},
			wantErr:   "this is an error",
			wantCalls: 2,
		},
	}

	for _, sut := range suts {
		t.Run(sut.caseName, func(t2 *testing.T) {
			calls = 0
			err := tinymodel.Train(sut.options)
			if sut.wantErr == "" {
				require.NoError(t2, err)
			} else {
				require.ErrorContains(t2, err, sut.wantErr)
			}
			require.Equal(t2, sut.wantCalls, calls)
		})
	}
}
