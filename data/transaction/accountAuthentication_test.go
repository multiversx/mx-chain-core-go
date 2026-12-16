package transaction

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"testing"

	"github.com/multiversx/mx-chain-core-go/core"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protowire"
)

type accountWireVector struct {
	Name       string `json:"name"`
	Unsigned   string `json:"unsigned_hex"`
	Digest     string `json:"intent_digest_hex"`
	Approval   string `json:"approval_hex"`
	Possession string `json:"possession_hex"`
	Wire       string `json:"signed_wire_hex"`
}

func loadAccountWireVectors(t testing.TB) []accountWireVector {
	t.Helper()
	data, err := os.ReadFile("testdata/account-authentication-v1.json")
	require.NoError(t, err)
	var fixture struct {
		Version uint32              `json:"version"`
		Vectors []accountWireVector `json:"vectors"`
	}
	require.NoError(t, json.Unmarshal(data, &fixture))
	require.Equal(t, uint32(1), fixture.Version)
	require.Len(t, fixture.Vectors, 2)
	return fixture.Vectors
}

func accountHex(t testing.TB, value string) []byte {
	t.Helper()
	b, err := hex.DecodeString(value)
	require.NoError(t, err)
	return b
}

func accountVectorTransaction(t testing.TB, v accountWireVector) *Transaction {
	t.Helper()
	tx := &Transaction{}
	require.NoError(t, tx.Unmarshal(accountHex(t, v.Wire)))
	return tx
}

func TestAccountAuthenticationWireVectors(t *testing.T) {
	t.Parallel()
	for _, v := range loadAccountWireVectors(t) {
		t.Run(v.Name, func(t *testing.T) {
			tx := accountVectorTransaction(t, v)
			require.NoError(t, tx.CheckAccountAuthenticationIntegrity())
			require.ErrorIs(t, tx.CheckIntegrity(), ErrAccountAuthenticationRequiresNewPath)
			_, err := tx.GetDataForSigning(nil, nil, nil)
			require.ErrorIs(t, err, ErrAccountAuthenticationRequiresNewPath)
			approval, possession, err := tx.AccountAuthenticationSigningData()
			require.NoError(t, err)
			require.Equal(t, accountHex(t, v.Approval), approval)
			require.Equal(t, accountHex(t, v.Possession), append([]byte{}, possession...))
			require.Equal(t, accountHex(t, v.Digest), approval[24:])
			encoded, err := tx.Marshal()
			require.NoError(t, err)
			require.Equal(t, accountHex(t, v.Wire), encoded)
			require.Len(t, encoded, tx.Size())
			tx.Signature = nil
			require.ErrorIs(t, tx.CheckAccountAuthenticationIntegrity(), ErrInvalidAccountAuthentication)
			tx.Authentication.PossessionSignature = nil
			encoded, err = tx.Marshal()
			require.NoError(t, err)
			require.Equal(t, accountHex(t, v.Unsigned), encoded)
			a, p, err := tx.AccountAuthenticationSigningData()
			require.NoError(t, err)
			require.Equal(t, approval, a)
			require.Equal(t, possession, p)
			require.ErrorIs(t, tx.CheckAccountAuthenticationIntegrity(), ErrInvalidAccountAuthentication)
		})
	}
}

func TestAccountAuthenticationRejectsNonNumericOperation(t *testing.T) {
	t.Parallel()

	const operationField = 5
	tx := accountVectorTransaction(t, loadAccountWireVectors(t)[0])
	envelope, err := tx.Authentication.Marshal()
	require.NoError(t, err)
	envelope = protowire.AppendTag(envelope, operationField, protowire.BytesType)
	envelope = protowire.AppendBytes(envelope, tx.Signature)

	var decoded AccountAuthentication
	require.Error(t, decoded.Unmarshal(envelope))
}

func TestAccountAuthenticationBindsTransactionFields(t *testing.T) {
	t.Parallel()
	changes := []struct {
		name   string
		change func(*Transaction)
	}{
		{"nonce", func(tx *Transaction) { tx.Nonce++ }},
		{"value", func(tx *Transaction) { tx.Value.Add(tx.Value, big.NewInt(1)) }},
		{"receiver", func(tx *Transaction) { tx.RcvAddr[0] ^= 1 }},
		{"receiver_username", func(tx *Transaction) { tx.RcvUserName = []byte("other") }},
		{"sender", func(tx *Transaction) { tx.SndAddr[0] ^= 1 }},
		{"sender_username", func(tx *Transaction) { tx.SndUserName = []byte("other") }},
		{"gas_price", func(tx *Transaction) { tx.GasPrice++ }},
		{"gas_limit", func(tx *Transaction) { tx.GasLimit++ }},
		{"data", func(tx *Transaction) { tx.Data = []byte("other") }},
		{"chain", func(tx *Transaction) { tx.ChainID = []byte("other") }},
		{"transaction_version", func(tx *Transaction) { tx.Version++ }},
		{"options", func(tx *Transaction) { tx.Options = 1 }},
		{"guardian", func(tx *Transaction) { tx.GuardianAddr = make([]byte, 32) }},
		{"guardian_signature", func(tx *Transaction) { tx.GuardianSignature = []byte{1} }},
		{"relayer", func(tx *Transaction) { tx.RelayerAddr = make([]byte, 32) }},
		{"relayer_signature", func(tx *Transaction) { tx.RelayerSignature = []byte{1} }},
		{"format_version", func(tx *Transaction) { tx.Authentication.FormatVersion++ }},
		{"policy_version", func(tx *Transaction) { tx.Authentication.PolicyVersion++ }},
		{"scheme", func(tx *Transaction) { tx.Authentication.SchemeID++ }},
		{"public_key", func(tx *Transaction) { tx.Authentication.PublicKey[0] ^= 1 }},
		{"operation", func(tx *Transaction) { tx.Authentication.Operation ^= 3 }},
		{"target_scheme", func(tx *Transaction) { tx.Authentication.RequestedSchemeID++ }},
		{"target_key", func(tx *Transaction) { tx.Authentication.RequestedPublicKey = []byte("other") }},
	}
	for _, v := range loadAccountWireVectors(t) {
		for _, tc := range changes {
			t.Run(v.Name+"/"+tc.name, func(t *testing.T) {
				tx := accountVectorTransaction(t, v)
				tc.change(tx)
				a, _, err := tx.AccountAuthenticationSigningData()
				if err == nil {
					require.NotEqual(t, accountHex(t, v.Approval), a)
				}
			})
		}
	}
}

func TestAccountAuthenticationBounds(t *testing.T) {
	t.Parallel()
	v := loadAccountWireVectors(t)[0]
	for _, tc := range []struct {
		name   string
		change func(*Transaction)
	}{
		{"missing_envelope", func(tx *Transaction) { tx.Authentication = nil }},
		{"transaction_version", func(tx *Transaction) { tx.Version++ }},
		{"format_version", func(tx *Transaction) { tx.Authentication.FormatVersion++ }},
		{"options", func(tx *Transaction) { tx.Options = 1 }},
		{"guardian_address", func(tx *Transaction) { tx.GuardianAddr = make([]byte, 32) }},
		{"guardian_signature", func(tx *Transaction) { tx.GuardianSignature = []byte{1} }},
		{"relayer_address", func(tx *Transaction) { tx.RelayerAddr = make([]byte, 32) }},
		{"relayer_signature", func(tx *Transaction) { tx.RelayerSignature = []byte{1} }},
		{"zero_scheme", func(tx *Transaction) { tx.Authentication.SchemeID = 0 }},
		{"empty_key", func(tx *Transaction) { tx.Authentication.PublicKey = nil }},
		{"large_key", func(tx *Transaction) { tx.Authentication.PublicKey = make([]byte, MaxAccountAuthenticationKeyBytes+1) }},
		{"large_signature", func(tx *Transaction) {
			tx.Signature = make([]byte, MaxAccountAuthenticationSignatureBytes+1)
		}},
		{"large_target_key", func(tx *Transaction) {
			tx.Authentication.RequestedPublicKey = make([]byte, MaxAccountAuthenticationKeyBytes+1)
		}},
		{"large_possession", func(tx *Transaction) {
			tx.Authentication.PossessionSignature = make([]byte, MaxAccountAuthenticationSignatureBytes+1)
		}},
		{"missing_value", func(tx *Transaction) { tx.Value = nil }},
		{"negative_value", func(tx *Transaction) { tx.Value = big.NewInt(-1) }},
		{"large_value", func(tx *Transaction) { tx.Value = new(big.Int).Lsh(big.NewInt(1), 256) }},
		{"empty_chain", func(tx *Transaction) { tx.ChainID = nil }},
		{"large_chain", func(tx *Transaction) { tx.ChainID = make([]byte, 33) }},
		{"short_sender", func(tx *Transaction) { tx.SndAddr = make([]byte, 31) }},
		{"long_receiver", func(tx *Transaction) { tx.RcvAddr = make([]byte, 33) }},
		{"large_data", func(tx *Transaction) { tx.Data = make([]byte, MaxAccountAuthenticationDataBytes+1) }},
		{"unknown_operation", func(tx *Transaction) { tx.Authentication.Operation = 99 }},
		{"possession_on_normal", func(tx *Transaction) { tx.Authentication.PossessionSignature = []byte{1} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := accountVectorTransaction(t, v)
			tc.change(tx)
			require.ErrorIs(t, tx.CheckAccountAuthenticationIntegrity(), ErrInvalidAccountAuthentication)
			_, _, err := tx.AccountAuthenticationSigningData()
			require.ErrorIs(t, err, ErrInvalidAccountAuthentication)
		})
	}
	var nilTx *Transaction
	require.ErrorIs(t, nilTx.CheckAccountAuthenticationIntegrity(), ErrInvalidAccountAuthentication)
	_, _, err := nilTx.AccountAuthenticationSigningData()
	require.ErrorIs(t, err, ErrInvalidAccountAuthentication)
}

func FuzzAccountAuthenticationWire(f *testing.F) {
	for _, v := range loadAccountWireVectors(f) {
		f.Add(accountHex(f, v.Wire))
	}
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, wire []byte) {
		if len(wire) > MaxAccountAuthenticationTransactionBytes {
			t.Skip()
		}
		tx := &Transaction{}
		if tx.Unmarshal(wire) != nil {
			return
		}
		before, err := tx.Marshal()
		require.NoError(t, err)
		a, p, err := tx.AccountAuthenticationSigningData()
		if err == nil {
			require.Len(t, a, 88)
			require.True(t, len(p) == 0 || len(p) == 88)
		}
		after, err := tx.Marshal()
		require.NoError(t, err)
		require.True(t, bytes.Equal(before, after))
	})
}

func TestAccountAuthenticationUpdateBounds(t *testing.T) {
	t.Parallel()
	v := loadAccountWireVectors(t)[1]
	for _, tc := range []struct {
		name   string
		change func(*Transaction)
	}{
		{"missing_target_scheme", func(tx *Transaction) { tx.Authentication.RequestedSchemeID = 0 }},
		{"missing_target_key", func(tx *Transaction) { tx.Authentication.RequestedPublicKey = nil }},
		{"different_receiver", func(tx *Transaction) { tx.RcvAddr[0] ^= 1 }},
		{"nonzero_value", func(tx *Transaction) { tx.Value.SetUint64(1) }},
		{"data", func(tx *Transaction) { tx.Data = []byte{1} }},
		{"sender_username", func(tx *Transaction) { tx.SndUserName = []byte("alice") }},
		{"receiver_username", func(tx *Transaction) { tx.RcvUserName = []byte("bob") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := accountVectorTransaction(t, v)
			tc.change(tx)
			require.ErrorIs(t, tx.CheckAccountAuthenticationIntegrity(), ErrInvalidAccountAuthentication)
			_, _, err := tx.AccountAuthenticationSigningData()
			require.ErrorIs(t, err, ErrInvalidAccountAuthentication)
		})
	}
	tx := accountVectorTransaction(t, v)
	tx.Authentication.PossessionSignature = nil
	require.ErrorIs(t, tx.CheckAccountAuthenticationIntegrity(), ErrInvalidAccountAuthentication)
	_, _, err := tx.AccountAuthenticationSigningData()
	require.NoError(t, err)
}

func TestAccountAuthenticationMaximumFields(t *testing.T) {
	t.Parallel()
	tx := accountVectorTransaction(t, loadAccountWireVectors(t)[0])
	tx.Authentication.PublicKey = make([]byte, MaxAccountAuthenticationKeyBytes)
	tx.Signature = make([]byte, MaxAccountAuthenticationSignatureBytes)
	tx.Data = make([]byte, MaxAccountAuthenticationDataBytes)
	tx.ChainID = make([]byte, 32)
	tx.SndUserName = make([]byte, core.MaxUserNameLength)
	tx.RcvUserName = make([]byte, core.MaxUserNameLength)
	tx.Value = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	require.NoError(t, tx.CheckAccountAuthenticationIntegrity())
	_, _, err := tx.AccountAuthenticationSigningData()
	require.NoError(t, err)
	tx.SndUserName = append(tx.SndUserName, 0)
	require.ErrorIs(t, tx.CheckAccountAuthenticationIntegrity(), ErrInvalidAccountAuthentication)
	tx.SndUserName = nil
	tx.RcvUserName = append(tx.RcvUserName, 0)
	require.ErrorIs(t, tx.CheckAccountAuthenticationIntegrity(), ErrInvalidAccountAuthentication)
}

func BenchmarkAccountAuthenticationSigningData(b *testing.B) {
	for _, v := range loadAccountWireVectors(b) {
		b.Run(v.Name, func(b *testing.B) {
			tx := accountVectorTransaction(b, v)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				_, _, err := tx.AccountAuthenticationSigningData()
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	b.Run("max_data", func(b *testing.B) {
		tx := accountVectorTransaction(b, loadAccountWireVectors(b)[0])
		tx.Data = make([]byte, MaxAccountAuthenticationDataBytes)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			_, _, err := tx.AccountAuthenticationSigningData()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestAccountAuthenticationWireSizeBeforeDecode(t *testing.T) {
	t.Parallel()
	largeData := protowire.AppendTag(nil, 9, protowire.BytesType)
	largeData = protowire.AppendBytes(largeData, make([]byte, MaxAccountAuthenticationTransactionBytes))
	require.NoError(t, CheckAccountAuthenticationWireSize(largeData))
	for _, wire := range [][]byte{
		append(protowire.AppendTag(nil, 18, protowire.BytesType), largeData...),
		protowire.AppendTag(bytes.Clone(largeData), 18, protowire.BytesType),
		append([]byte{0}, largeData...),
		append([]byte{0x0b}, largeData...),
		append([]byte{0x0c}, largeData...),
		append(bytes.Clone(largeData), 0x12, 0xff),
	} {
		require.ErrorIs(t, CheckAccountAuthenticationWireSize(wire), ErrInvalidAccountAuthentication)
	}
	for _, size := range []int{0, MaxAccountAuthenticationTransactionBytes} {
		require.NoError(t, CheckAccountAuthenticationWireSize(make([]byte, size)))
	}
}

func FuzzAccountAuthenticationWireSize(f *testing.F) {
	f.Add([]byte{0x92, 0x01})
	f.Add([]byte{0x08, 0x01})
	f.Add([]byte{0x0b})
	f.Fuzz(func(t *testing.T, prefix []byte) {
		if len(prefix) > 1024 {
			t.Skip()
		}
		wire := protowire.AppendTag(bytes.Clone(prefix), 9, protowire.BytesType)
		wire = protowire.AppendBytes(wire, make([]byte, MaxAccountAuthenticationTransactionBytes))
		if CheckAccountAuthenticationWireSize(wire) != nil {
			return
		}
		tx := &Transaction{}
		if tx.Unmarshal(wire) == nil {
			require.Nil(t, tx.Authentication)
		}
	})
}
