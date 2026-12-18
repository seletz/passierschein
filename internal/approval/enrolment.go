package approval

// The types of the messages for the enrolment of a device (UC21).
const (
	TypeEnrolment       = "device_enrolment"
	TypeEnrolmentAnswer = "device_enrolment_answer"
)

// EnrolmentStep is the step of an enrolment that the app shows. The daemon
// starts the app one time for each step.
type EnrolmentStep string

// The steps of an enrolment (D108).
const (
	// StepOpen asks for the auth key and for Touch ID.
	StepOpen EnrolmentStep = "open"
	// StepShow shows the QR code until the daemon ends the app.
	StepShow EnrolmentStep = "show"
	// StepConfirm shows the fingerprint and asks for the name and Touch ID.
	StepConfirm EnrolmentStep = "confirm"
)

// EnrolmentRequest is the message of one step to the app.
type EnrolmentRequest struct {
	Version        int           `json:"version"`
	Type           string        `json:"type"`
	EnrolmentID    string        `json:"enrolment_id"`
	Step           EnrolmentStep `json:"step"`
	TimeoutSeconds int           `json:"timeout_seconds"`
	// QR is the text of the QR code (show). It is a secret: it holds the auth
	// key and the code.
	QR string `json:"qr,omitempty"`
	// Fingerprint covers both keys of the device (confirm).
	Fingerprint string `json:"fingerprint,omitempty"`
	// ClaimedName is the name that the node gives itself (confirm).
	ClaimedName string `json:"claimed_name,omitempty"`
	// TakenNames are the names of the enrolled devices (confirm).
	TakenNames []string `json:"taken_names,omitempty"`
}

// String names the step only. The message can hold a secret.
func (r EnrolmentRequest) String() string { return "enrolment step " + string(r.Step) }

// GoString does the same for the verb %#v.
func (r EnrolmentRequest) GoString() string { return r.String() }

// EnrolmentAnswer is the answer of the human to one step. An outcome other
// than approved holds neither the auth key nor the name.
type EnrolmentAnswer struct {
	Version     int     `json:"version"`
	Type        string  `json:"type"`
	EnrolmentID string  `json:"enrolment_id"`
	Outcome     Outcome `json:"outcome"`
	// AuthKey is the auth key for the node of the app (open). It is a secret.
	AuthKey string `json:"auth_key,omitempty"`
	// Name is the name of the device (confirm).
	Name  string         `json:"name,omitempty"`
	Auth  *AuthResult    `json:"auth,omitempty"`
	Error *DecisionError `json:"error,omitempty"`
}

// String names the outcome only. The answer can hold a secret.
func (a EnrolmentAnswer) String() string { return "enrolment outcome " + string(a.Outcome) }

// GoString does the same for the verb %#v.
func (a EnrolmentAnswer) GoString() string { return a.String() }
