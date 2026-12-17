package tinymodel

import "fmt"

type BinaryArray [8][8]byte
type BinarySlice [][8]byte

type Parameter struct {
	human  float64
	binary BinaryArray
}

func (p *Parameter) EnsureNotNil(name string) error {
	if p == nil {
		return fmt.Errorf("Parameter %s is nil in model weights", name)
	}
	return nil
}

func (p *Parameter) UpdateParameter(binarySlice BinarySlice) error {
	b, err := ensureBinaryLength(binarySlice)
	if err != nil {
		return err
	}

	f64, err := decodeFloat64(b)
	if err != nil {
		return err
	}

	p.binary = b
	p.human = f64
	return nil
}

func (p *Parameter) GetParameter() (float64, BinaryArray) {
	return p.human, p.binary
}

func ensureBinaryLength(rows BinarySlice) (BinaryArray, error) {
	if len(rows) > 8 {
		return BinaryArray{}, fmt.Errorf("expected no more than 8 rows for float64, got %d", len(rows))
	}

	var r BinaryArray
	copy(r[:], rows)

	return r, nil
}
