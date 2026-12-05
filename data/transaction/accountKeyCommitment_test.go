package transaction

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccountKeyCommitmentGoldenAndBinding(t *testing.T) {
	t.Parallel()
	chain := []byte("mx-account-profile-test")
	account := accountHex(t, "03a107bff3ce10be1d70dd18e74bc09967e4d6309ba50d5f1ddc8664125531b8")
	key := accountHex(t, "0279be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798")
	digest, err := AccountKeyCommitment(chain, account, 0xffff0002, key)
	require.NoError(t, err)
	require.Equal(t, accountHex(t, "31d7bc01224dc12bfde39d647ec61373c6ddab219d052bb400f2a1740341e20b6418be1e3c38069f6db6084430a4421973e2c4554c7cf6b0b64ccb1d21ad52cb"), digest)
	for _, tc := range []struct {
		chain, account, key []byte
		scheme              uint32
	}{
		{[]byte("other"), account, key, 0xffff0002},
		{chain, bytes.Repeat([]byte{1}, 32), key, 0xffff0002},
		{chain, account, []byte{1}, 0xffff0002},
		{chain, account, key, 0xffff0001},
	} {
		changed, e := AccountKeyCommitment(tc.chain, tc.account, tc.scheme, tc.key)
		require.NoError(t, e)
		require.NotEqual(t, digest, changed)
	}
}

func TestAccountKeyCommitmentBounds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		chain, address, key int
		scheme              uint32
		valid               bool
	}{
		{1, 32, 1, 1, true}, {32, 32, MaxAccountAuthenticationKeyBytes, 1, true},
		{0, 32, 1, 1, false}, {33, 32, 1, 1, false}, {1, 31, 1, 1, false},
		{1, 33, 1, 1, false}, {1, 32, 0, 1, false}, {1, 32, MaxAccountAuthenticationKeyBytes + 1, 1, false},
		{1, 32, 1, 0, false},
	} {
		result, err := AccountKeyCommitment(make([]byte, tc.chain), make([]byte, tc.address), tc.scheme, make([]byte, tc.key))
		if tc.valid {
			require.NoError(t, err)
			require.Len(t, result, 64)
		} else {
			require.ErrorIs(t, err, ErrInvalidAccountAuthentication)
			require.Nil(t, result)
		}
	}
}
