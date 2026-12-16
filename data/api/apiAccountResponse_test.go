package api_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/multiversx/mx-chain-core-go/data/api"
	"github.com/stretchr/testify/require"
)

func TestAccountResponseAuthenticationJSON(t *testing.T) {
	t.Parallel()

	account := api.AccountResponse{Address: "alice", Nonce: 7}
	encoded, err := json.Marshal(account)
	require.NoError(t, err)
	const legacy = `{"address":"alice","nonce":7,"balance":"","username":"","code":"","codeHash":null,` +
		`"rootHash":null,"codeMetadata":null,"developerReward":"","ownerAddress":""}`
	require.Equal(t, legacy, string(encoded))

	account.Authentication = &api.AccountAuthenticationResponse{
		PolicyVersion: math.MaxUint64, SchemeID: 2, KeyCommitment: "abcd",
	}
	encoded, err = json.Marshal(account)
	require.NoError(t, err)
	var response map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &response))
	require.JSONEq(t, `{"policyVersion":"18446744073709551615","schemeID":2,"keyCommitment":"abcd"}`,
		string(response["authentication"]))
	var decoded api.AccountResponse
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	require.Equal(t, account, decoded)
}
