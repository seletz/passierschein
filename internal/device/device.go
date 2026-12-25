// Package device is the daemon part of the approval on an own device of the
// human (D98). A device is an iPhone or an iPad with the app of
// Passierschein. The daemon has a node for the approval in a tailnet of its
// own, apart from the worlds (D105).
//
// The protocol of the device is HTTP with JSON on this node. It is apart
// from the agent protocol and from the admin socket. It serves only three
// things: the enrolment, the fetch of the waiting request and the decision.
//
//   - POST /v1/enrol: the enrolment of a device, only while the window is
//     open and only for a node that is not in the list (D108).
//   - POST /v1/challenge, then POST /v1/pending: the device signs a fresh
//     random value with the key without biometry and gets the waiting
//     request (D123). No waiting request is the status 204.
//   - POST /v1/requests/{id}/decision: the signed decision (D107).
//
// [Handler] checks the node of each request before anything else. [Desk]
// holds the state. No message holds a secret value (D34).
package device

import "errors"

// Node is the node of the tailnet that sends a request, as WhoIs names it.
type Node struct {
	// ID is the stable ID of the node.
	ID string
	// Name is the name that the node gives itself. It is no fact.
	Name string
}

// Errors of the protocol. The text is for the log of the daemon and the
// audit log. The device gets the code of [Handler] only.
var (
	// ErrRejected: the node is not a device of the list.
	ErrRejected = errors.New("the node is not a device of the list")
	// ErrEnrolClosed: no enrolment is open.
	ErrEnrolClosed = errors.New("no enrolment is open")
	// ErrUnavailable: the daemon cannot handle the request now.
	ErrUnavailable = errors.New("the approval on a device is not available")
	// ErrNothing: no request waits for the device.
	ErrNothing = errors.New("no request waits")
	// ErrFormat: the message is not valid.
	ErrFormat = errors.New("the message is not valid")
	// ErrSignature: the signature does not fit the key of the device.
	ErrSignature = errors.New("the signature is not valid")
)
