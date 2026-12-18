package transaction

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCostResponseStructure(t *testing.T) {
	t.Parallel()

	costResponse := &CostResponse{
		GasUnits:      10000,
		ReturnMessage: "",
	}

	costResponseBytes, err := json.Marshal(costResponse)
	require.Nil(t, err)
	require.NotNil(t, costResponseBytes)

	costResponseMap := make(map[string]interface{})
	err = json.Unmarshal(costResponseBytes, &costResponseMap)
	require.Nil(t, err)

	// DO NOT CHANGE THIS CONST IN ORDER TO KEEP THE BACKWARDS COMPATIBILITY
	keyForGasUnits := "txGasUnits"
	gasUnitsFloat, ok := costResponseMap[keyForGasUnits].(float64)
	require.True(t, ok)
	require.Equal(t, uint64(10000), uint64(gasUnitsFloat))
}

func TestApiTransactionResultAuthenticationJSON(t *testing.T) {
	t.Parallel()

	const base = `{"type":"normal","nonce":7,"round":11,"epoch":3,"signature":"aa",` +
		`"sourceShard":0,"destinationShard":0,"options":0`
	for _, tc := range []struct {
		name string
		want string
	}{
		{"legacy", base + `}`},
		{"payment", base + `,"authentication":{"formatVersion":1,"schemeID":2,"publicKey":"bb","operation":1}}`},
		{"registration", base + `,"authentication":{"formatVersion":1,"schemeID":1,"publicKey":"bb",` +
			`"operation":2,"requestedSchemeID":2,"requestedPublicKey":"cc","possessionSignature":"dd"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var result ApiTransactionResult
			require.NoError(t, json.Unmarshal([]byte(tc.want), &result))
			encoded, err := json.Marshal(result)
			require.NoError(t, err)
			require.JSONEq(t, tc.want, string(encoded))
		})
	}
}
