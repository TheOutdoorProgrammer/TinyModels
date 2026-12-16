package tinymodel_test

import (
	"testing"

	"github.com/TheOutdoorProgrammer/TinyModels/tinymodel"
	"github.com/stretchr/testify/require"
)

func TestEnsureBitsAreNotDirectlyChangeable(t *testing.T) {
	var p tinymodel.Parameter

	myBinary := tinymodel.BinarySlice{{1, 1, 1, 1}, {1, 1, 1, 1}}
	err := p.UpdateParameter(myBinary)
	require.NoError(t, err)

	_, b := p.GetParameter()
	b[0][0] = 0

	_, b2 := p.GetParameter()

	require.Equal(t, myBinary[0][0], b2[0][0])
}
