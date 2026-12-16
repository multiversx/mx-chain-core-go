package api

// AccountResponse is the data transfer object to be returned on API when requesting an address data
type AccountResponse struct {
	Address         string            `json:"address"`
	Nonce           uint64            `json:"nonce"`
	Balance         string            `json:"balance"`
	Username        string            `json:"username"`
	Code            string            `json:"code"`
	CodeHash        []byte            `json:"codeHash"`
	RootHash        []byte            `json:"rootHash"`
	CodeMetadata    []byte            `json:"codeMetadata"`
	DeveloperReward string            `json:"developerReward"`
	OwnerAddress    string            `json:"ownerAddress"`
	Pairs           map[string]string `json:"pairs,omitempty"`

	Authentication *AccountAuthenticationResponse `json:"authentication,omitempty"`
}

// AccountAuthenticationResponse describes the key registered at the queried block.
type AccountAuthenticationResponse struct {
	PolicyVersion uint64 `json:"policyVersion,string"`
	SchemeID      uint32 `json:"schemeID"`
	KeyCommitment string `json:"keyCommitment"`
}
