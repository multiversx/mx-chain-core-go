package transaction_test

import (
	"encoding/hex"
	"encoding/json"
	"math"
	"math/big"
	"testing"

	"github.com/multiversx/mx-chain-core-go/data/mock"
	"github.com/multiversx/mx-chain-core-go/data/transaction"
	"github.com/multiversx/mx-chain-core-go/marshal"
	"github.com/stretchr/testify/require"
)

func TestFrontendTransactionLegacySigningBytes(t *testing.T) {
	t.Parallel()

	tx := &transaction.Transaction{
		Nonce: 7, Value: big.NewInt(9), RcvAddr: []byte("bob"), SndAddr: []byte("alice"),
		GasPrice: 10, GasLimit: 50, Data: []byte("pay"), Signature: []byte{1, 2},
		ChainID: []byte("D"), Version: 3,
		GuardianAddr: []byte("g"), GuardianSignature: []byte{3},
		RelayerAddr: []byte("r"), RelayerSignature: []byte{4},
	}
	encoder := &mock.PubkeyConverterStub{
		EncodeCalled: func(address []byte) (string, error) { return string(address), nil },
	}
	message, err := tx.GetDataForSigning(encoder, &marshal.TxJsonMarshalizer{}, &mock.HasherMock{})
	require.NoError(t, err)
	const expected = `{"nonce":7,"value":"9","receiver":"bob","sender":"alice","gasPrice":10,"gasLimit":50,` +
		`"data":"cGF5","chainID":"D","version":3,"guardian":"g","relayer":"r"}`
	require.Equal(t, expected, string(message))

	wire, err := tx.Marshal()
	require.NoError(t, err)
	require.Equal(t, "0807120200091a03626f622a05616c696365380a40324a037061795201445803620201027201677a0103820101728a010104",
		hex.EncodeToString(wire))
}

func TestFrontendTransactionAuthenticationJSON(t *testing.T) {
	t.Parallel()

	const base = `{"nonce":0,"value":"0","receiver":"alice","sender":"alice","gasPrice":1,"gasLimit":2,` +
		`"signature":"aa","chainID":"D","version":3`
	for _, tc := range []struct {
		name string
		auth *transaction.FrontendAccountAuthentication
		want string
	}{
		{"legacy", nil, base + `}`},
		{
			name: "normal",
			auth: &transaction.FrontendAccountAuthentication{
				FormatVersion: 1, PolicyVersion: math.MaxUint64, SchemeID: 2,
				PublicKey: "bb", Operation: transaction.AccountOperationNormal,
			},
			want: base + `,"authentication":{"formatVersion":1,"policyVersion":"18446744073709551615",` +
				`"schemeID":2,"publicKey":"bb","operation":1}}`,
		},
		{
			name: "registration",
			auth: &transaction.FrontendAccountAuthentication{
				FormatVersion: 1, SchemeID: 1, PublicKey: "bb", Operation: transaction.AccountOperationUpdate,
				RequestedSchemeID: 2, RequestedPublicKey: "cc", PossessionSignature: "dd",
			},
			want: base + `,"authentication":{"formatVersion":1,"policyVersion":"0","schemeID":1,"publicKey":"bb",` +
				`"operation":2,"requestedSchemeID":2,"requestedPublicKey":"cc","possessionSignature":"dd"}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := transaction.FrontendTransaction{
				Value: "0", Receiver: "alice", Sender: "alice", GasPrice: 1, GasLimit: 2,
				Signature: "aa", ChainID: "D", Version: 3, Authentication: tc.auth,
			}
			encoded, err := json.Marshal(tx)
			require.NoError(t, err)
			require.JSONEq(t, tc.want, string(encoded))
			var decoded transaction.FrontendTransaction
			require.NoError(t, json.Unmarshal(encoded, &decoded))
			require.Equal(t, tx, decoded)
		})
	}
}
