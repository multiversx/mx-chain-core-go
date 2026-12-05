package transaction

import (
	"bytes"
	"crypto/sha3"
	"encoding/binary"
	"errors"

	"github.com/multiversx/mx-chain-core-go/core"
	"google.golang.org/protobuf/encoding/protowire"
)

const (
	AccountAuthenticationFormatVersion       uint32 = 1
	AccountAuthenticationTransactionVersion  uint32 = 3
	AccountOperationNormal                   uint32 = 1
	AccountOperationUpdate                   uint32 = 2
	MaxAccountAuthenticationKeyBytes                = 16 << 10
	MaxAccountAuthenticationSignatureBytes          = 16 << 10
	MaxAccountAuthenticationDataBytes               = 64 << 10
	MaxAccountAuthenticationTransactionBytes        = 128 << 10
)

const (
	accountKeyCommitmentDomain = "MX-ACCOUNT-KEY-v1"
	accountIntentDomain        = "MX-TX-AUTH-v1"
	accountSigningDomain       = "MX-ACCOUNT-SIGN-v1"

	accountSignatureScope byte = 1
	accountApprovalRole   byte = 1
	accountPossessionRole byte = 2

	accountAuthenticationFieldNumber     = 18
	accountAuthenticationAddressBytes    = 32
	maxAccountAuthenticationChainIDBytes = 32
	maxAccountAuthenticationValueBits    = 256
	accountLengthPrefixBytes             = 2
	accountSchemeIDBytes                 = 4
)

var ErrInvalidAccountAuthentication = errors.New("invalid account authentication")
var ErrAccountAuthenticationRequiresNewPath = errors.New("account authentication requires the enabled account verification path")

// AccountKeyCommitment binds bounded key bytes; the scheme verifier checks their canonical encoding.
func AccountKeyCommitment(chain, account []byte, scheme uint32, key []byte) ([]byte, error) {
	if len(chain) == 0 || len(chain) > maxAccountAuthenticationChainIDBytes || len(account) != accountAuthenticationAddressBytes ||
		scheme == 0 || len(key) == 0 || len(key) > MaxAccountAuthenticationKeyBytes {
		return nil, ErrInvalidAccountAuthentication
	}
	preimageSize := len(accountKeyCommitmentDomain) + 1 + accountLengthPrefixBytes + len(chain) +
		len(account) + accountSchemeIDBytes + accountLengthPrefixBytes + len(key)
	preimage := make([]byte, 0, preimageSize)
	preimage = append(preimage, accountKeyCommitmentDomain...)
	preimage = append(preimage, accountSignatureScope)
	preimage = binary.BigEndian.AppendUint16(preimage, uint16(len(chain)))
	preimage = append(preimage, chain...)
	preimage = append(preimage, account...)
	preimage = binary.BigEndian.AppendUint32(preimage, scheme)
	preimage = binary.BigEndian.AppendUint16(preimage, uint16(len(key)))
	preimage = append(preimage, key...)
	digest := sha3.Sum512(preimage)
	return digest[:], nil
}

// CheckAccountAuthenticationWireSize bounds new envelopes before decoding without restricting legacy data sizes.
func CheckAccountAuthenticationWireSize(wire []byte) error {
	if len(wire) <= MaxAccountAuthenticationTransactionBytes {
		return nil
	}
	for len(wire) > 0 {
		field, kind, n := protowire.ConsumeTag(wire)
		if n < 0 || field == accountAuthenticationFieldNumber || kind == protowire.StartGroupType || kind == protowire.EndGroupType {
			return ErrInvalidAccountAuthentication
		}
		wire = wire[n:]
		n = protowire.ConsumeFieldValue(field, kind, wire)
		if n < 0 {
			return ErrInvalidAccountAuthentication
		}
		wire = wire[n:]
	}
	return nil
}

func (tx *Transaction) CheckAccountAuthenticationIntegrity() error {
	return tx.checkAccountAuthentication(true)
}

func (tx *Transaction) checkAccountAuthentication(requireSignatures bool) error {
	if tx == nil || tx.Authentication == nil || tx.Version != AccountAuthenticationTransactionVersion || tx.Options != 0 {
		return ErrInvalidAccountAuthentication
	}
	auth := tx.Authentication
	if auth.FormatVersion != AccountAuthenticationFormatVersion || auth.SchemeID == 0 ||
		len(auth.PublicKey) == 0 || len(auth.PublicKey) > MaxAccountAuthenticationKeyBytes ||
		len(auth.Signature) > MaxAccountAuthenticationSignatureBytes ||
		len(auth.PossessionSignature) > MaxAccountAuthenticationSignatureBytes ||
		len(auth.RequestedPublicKey) > MaxAccountAuthenticationKeyBytes {
		return ErrInvalidAccountAuthentication
	}
	if err := tx.checkAccountAuthenticationFields(); err != nil {
		return err
	}
	if err := tx.checkAccountAuthenticationOperation(requireSignatures); err != nil {
		return err
	}
	if (requireSignatures && len(auth.Signature) == 0) || tx.Size() > MaxAccountAuthenticationTransactionBytes {
		return ErrInvalidAccountAuthentication
	}
	return nil
}

func (tx *Transaction) checkAccountAuthenticationFields() error {
	if len(tx.Signature) != 0 {
		return ErrInvalidAccountAuthentication
	}
	if len(tx.GuardianAddr) != 0 || len(tx.GuardianSignature) != 0 {
		return ErrInvalidAccountAuthentication
	}
	if len(tx.RelayerAddr) != 0 || len(tx.RelayerSignature) != 0 {
		return ErrInvalidAccountAuthentication
	}
	if len(tx.SndAddr) != accountAuthenticationAddressBytes || len(tx.RcvAddr) != accountAuthenticationAddressBytes ||
		len(tx.ChainID) == 0 || len(tx.ChainID) > maxAccountAuthenticationChainIDBytes {
		return ErrInvalidAccountAuthentication
	}
	if len(tx.SndUserName) > core.MaxUserNameLength || len(tx.RcvUserName) > core.MaxUserNameLength ||
		len(tx.Data) > MaxAccountAuthenticationDataBytes {
		return ErrInvalidAccountAuthentication
	}
	if tx.Value == nil || tx.Value.Sign() < 0 || tx.Value.BitLen() > maxAccountAuthenticationValueBits {
		return ErrInvalidAccountAuthentication
	}
	return nil
}

func (tx *Transaction) checkAccountAuthenticationOperation(requireSignatures bool) error {
	auth := tx.Authentication
	switch auth.Operation {
	case AccountOperationNormal:
		if auth.RequestedSchemeID != 0 || len(auth.RequestedPublicKey) != 0 || len(auth.PossessionSignature) != 0 {
			return ErrInvalidAccountAuthentication
		}
	case AccountOperationUpdate:
		if auth.RequestedSchemeID == 0 || len(auth.RequestedPublicKey) == 0 || !bytes.Equal(tx.SndAddr, tx.RcvAddr) ||
			tx.Value.Sign() != 0 || len(tx.Data) != 0 || len(tx.SndUserName) != 0 || len(tx.RcvUserName) != 0 ||
			(requireSignatures && len(auth.PossessionSignature) == 0) {
			return ErrInvalidAccountAuthentication
		}
	default:
		return ErrInvalidAccountAuthentication
	}
	return nil
}

// AccountAuthenticationSigningData returns approval and optional possession messages from one intent hash.
func (tx *Transaction) AccountAuthenticationSigningData() ([]byte, []byte, error) {
	if err := tx.checkAccountAuthentication(false); err != nil {
		return nil, nil, err
	}
	unsigned := *tx
	auth := *tx.Authentication
	auth.Signature, auth.PossessionSignature = nil, nil
	unsigned.Authentication = &auth
	encoded, err := unsigned.Marshal()
	if err != nil {
		return nil, nil, err
	}
	hasher := sha3.New512()
	_, _ = hasher.Write([]byte(accountIntentDomain))
	_, _ = hasher.Write([]byte{accountSignatureScope})
	_, _ = hasher.Write(encoded)
	digest := hasher.Sum(nil)
	approval := accountSigningMessage(auth.SchemeID, accountApprovalRole, digest)
	var possession []byte
	if auth.Operation == AccountOperationUpdate {
		possession = accountSigningMessage(auth.RequestedSchemeID, accountPossessionRole, digest)
	}
	return approval, possession, nil
}

func accountSigningMessage(scheme uint32, role byte, digest []byte) []byte {
	message := make([]byte, 0, len(accountSigningDomain)+1+1+accountSchemeIDBytes+len(digest))
	message = append(message, accountSigningDomain...)
	message = append(message, accountSignatureScope, role)
	message = binary.BigEndian.AppendUint32(message, scheme)
	message = append(message, digest...)
	return message
}
