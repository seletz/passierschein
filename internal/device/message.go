package device

// EnrolRequest is the message of a device that enrols. The code of the
// enrolment is never part of it (D128).
type EnrolRequest struct {
	// Key is the public key of the approval, in X9.63 form.
	Key []byte `json:"key"`
	// PlainKey is the public key without biometry, in X9.63 form.
	PlainKey []byte `json:"plain_key"`
	// Proof is HMAC-SHA-256 with the code over [DomainEnrol] and both keys.
	Proof []byte `json:"proof"`
	// PushToken is the device token for notices. It can be empty: the human
	// can forbid notices (UC21).
	PushToken string `json:"push_token,omitempty"`
}

// Challenge is the answer to a request for a fetch.
type Challenge struct {
	// Challenge is a random value that is valid one time.
	Challenge string `json:"challenge"`
}

// Result is the answer to a decision that the daemon accepted.
type Result struct {
	// Decision is the accepted decision.
	Decision string `json:"decision"`
	// Credentials is the number of approved entries.
	Credentials int `json:"credentials"`
	// Lifetime is the lifetime of the grant.
	Lifetime int64 `json:"lifetime_seconds"`
}
