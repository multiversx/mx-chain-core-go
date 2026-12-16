package transaction

// FrontendTransaction represents the DTO used in transaction signing/validation.
type FrontendTransaction struct {
	Nonce             uint64 `json:"nonce"`
	Value             string `json:"value"`
	Receiver          string `json:"receiver"`
	Sender            string `json:"sender"`
	SenderUsername    []byte `json:"senderUsername,omitempty"`
	ReceiverUsername  []byte `json:"receiverUsername,omitempty"`
	GasPrice          uint64 `json:"gasPrice"`
	GasLimit          uint64 `json:"gasLimit"`
	Data              []byte `json:"data,omitempty"`
	Signature         string `json:"signature,omitempty"`
	ChainID           string `json:"chainID"`
	Version           uint32 `json:"version"`
	Options           uint32 `json:"options,omitempty"`
	GuardianAddr      string `json:"guardian,omitempty"`
	GuardianSignature string `json:"guardianSignature,omitempty"`
	RelayerAddr       string `json:"relayer,omitempty"`
	RelayerSignature  string `json:"relayerSignature,omitempty"`

	Authentication *FrontendAccountAuthentication `json:"authentication,omitempty"`
}

// FrontendAccountAuthentication describes how to verify the transaction's top-level signature.
type FrontendAccountAuthentication struct {
	FormatVersion       uint32 `json:"formatVersion"`
	PolicyVersion       uint64 `json:"policyVersion,string"`
	SchemeID            uint32 `json:"schemeID"`
	PublicKey           string `json:"publicKey"`
	Operation           uint32 `json:"operation"`
	RequestedSchemeID   uint32 `json:"requestedSchemeID,omitempty"`
	RequestedPublicKey  string `json:"requestedPublicKey,omitempty"`
	PossessionSignature string `json:"possessionSignature,omitempty"`
}
