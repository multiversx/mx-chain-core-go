package api_test

import (
	"encoding/json"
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

	account.Authentication = []api.AccountAuthenticationResponse{
		{SchemeID: 2, KeyCommitment: "abcd"},
		{SchemeID: 3, KeyCommitment: "cdef"},
	}
	encoded, err = json.Marshal(account)
	require.NoError(t, err)
	var response map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &response))
	require.JSONEq(t, `[{"schemeID":2,"keyCommitment":"abcd"},{"schemeID":3,"keyCommitment":"cdef"}]`,
		string(response["authentication"]))
	var decoded api.AccountResponse
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	require.Equal(t, account, decoded)
}
