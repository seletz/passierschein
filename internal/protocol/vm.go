package protocol

import "time"

// Message types of the admin socket for the admission of VMs (D87).
const (
	// TypeVMsList asks for the waiting and the admitted VMs of each world.
	TypeVMsList Type = "vms_list"
	// TypeVMs is the answer to vms_list.
	TypeVMs Type = "vms"
	// TypeVMChange admits, changes, removes or discards one VM.
	TypeVMChange Type = "vm_change"
	// TypeVMChanged is the answer to vm_change.
	TypeVMChanged Type = "vm_changed"
)

// The actions of [VMChange].
const (
	// VMAdmit confirms a waiting VM.
	VMAdmit = "admit"
	// VMUpdate changes the name and the project of an admitted VM.
	VMUpdate = "update"
	// VMRemove removes an admitted VM.
	VMRemove = "remove"
	// VMDiscard discards the attempt of a waiting VM (D139).
	VMDiscard = "discard"
)

// maxNodeID is the longest ID of a node in a message. The configuration
// has the same limit (config.ValidNodeID).
const maxNodeID = 64

// VMsList asks for the VMs of each world.
type VMsList struct {
	Header
	// ID is the correlation ID.
	ID string `json:"id"`
}

// VMs is the answer to [VMsList].
type VMs struct {
	Header
	// ID is the correlation ID of the request.
	ID string `json:"id"`
	// Worlds has one entry for each world, in the order of the
	// configuration.
	Worlds []WorldVMs `json:"worlds"`
}

// WorldVMs holds the VMs of one world.
type WorldVMs struct {
	// World is the name of the world.
	World string `json:"world"`
	// Projects lists the projects that a VM of the world can have (D92).
	Projects []string `json:"projects"`
	// Waiting lists the VMs that tried to connect and that the human did
	// not admit, the oldest first. The daemon holds them only in memory.
	Waiting []WaitingVM `json:"waiting"`
	// Rejected lists the VMs whose attempt the human discarded, the oldest
	// first. The daemon holds them only in memory.
	Rejected []RejectedVM `json:"rejected"`
	// Admitted lists the admitted VMs.
	Admitted []AdmittedVM `json:"admitted"`
}

// WaitingVM is a VM that waits for the admission.
type WaitingVM struct {
	// NodeID is the stable ID of the node from WhoIs.
	NodeID string `json:"node_id"`
	// ClaimedName is the name that the node gives itself. It is no fact.
	ClaimedName string `json:"claimed_name"`
	// Tags lists the tags of the node from WhoIs.
	Tags []string `json:"tags"`
	// FirstSeen is the time of the first attempt.
	FirstSeen time.Time `json:"first_seen"`
}

// RejectedVM is a VM whose attempt the human discarded (D139).
type RejectedVM struct {
	// NodeID, ClaimedName and Tags are those of the [WaitingVM].
	NodeID      string   `json:"node_id"`
	ClaimedName string   `json:"claimed_name"`
	Tags        []string `json:"tags"`
	// Until is the end of the rejection. A new attempt waits again after it.
	Until time.Time `json:"until"`
}

// AdmittedVM is the assignment of a VM in the configuration.
type AdmittedVM struct {
	// NodeID is the stable ID of the node.
	NodeID string `json:"node_id"`
	// Name is the name that the human gave to the VM.
	Name string `json:"name"`
	// Project is the project of each request of the VM.
	Project string `json:"project"`
}

// VMChange admits, changes, removes or discards one VM. The daemon writes the
// change into the configuration and applies it (D91). A discard changes only
// the memory of the daemon.
type VMChange struct {
	Header
	// ID is the correlation ID.
	ID string `json:"id"`
	// Action is [VMAdmit], [VMUpdate], [VMRemove] or [VMDiscard].
	Action string `json:"action"`
	// World and NodeID name the VM together (D83).
	World  string `json:"world"`
	NodeID string `json:"node_id"`
	// Name is the new name of the VM. It is empty for [VMRemove] and
	// [VMDiscard].
	Name string `json:"name,omitempty"`
	// Project is the new project of the VM. It is empty for [VMRemove] and
	// [VMDiscard].
	Project string `json:"project,omitempty"`
}

// VMChanged is the answer to [VMChange].
type VMChanged struct {
	Header
	// ID is the correlation ID of the request.
	ID string `json:"id"`
	// EndedSessions is the number of sessions of the VM that the change
	// ended, with their grants.
	EndedSessions int `json:"ended_sessions"`
}

// MessageType returns [TypeVMsList].
func (*VMsList) MessageType() Type { return TypeVMsList }

// MessageType returns [TypeVMs].
func (*VMs) MessageType() Type { return TypeVMs }

// MessageType returns [TypeVMChange].
func (*VMChange) MessageType() Type { return TypeVMChange }

// MessageType returns [TypeVMChanged].
func (*VMChanged) MessageType() Type { return TypeVMChanged }

// Validate checks the message.
func (m *VMsList) Validate() error { return checkID("id", m.ID) }

// Validate checks the message.
func (m *VMs) Validate() error {
	if err := checkID("id", m.ID); err != nil {
		return err
	}
	for _, w := range m.Worlds {
		if err := checkText("world", w.World, MaxClaimLength, false); err != nil {
			return err
		}
		for _, v := range w.Waiting {
			if err := firstError(
				checkText("node_id", v.NodeID, maxNodeID, false),
				checkText("claimed_name", v.ClaimedName, MaxClaimLength, false),
			); err != nil {
				return err
			}
		}
		for _, v := range w.Rejected {
			if err := firstError(
				checkText("node_id", v.NodeID, maxNodeID, false),
				checkText("claimed_name", v.ClaimedName, MaxClaimLength, false),
			); err != nil {
				return err
			}
		}
		for _, v := range w.Admitted {
			if err := firstError(
				checkText("node_id", v.NodeID, maxNodeID, false),
				checkText("name", v.Name, MaxClaimLength, false),
				checkText("project", v.Project, MaxClaimLength, false),
			); err != nil {
				return err
			}
		}
	}
	return nil
}

// Validate checks the message.
func (m *VMChange) Validate() error {
	if err := firstError(
		checkID("id", m.ID),
		checkText("world", m.World, MaxClaimLength, false),
		checkText("node_id", m.NodeID, maxNodeID, false),
		checkText("name", m.Name, MaxClaimLength, false),
		checkText("project", m.Project, MaxClaimLength, false),
	); err != nil {
		return err
	}
	if m.World == "" || m.NodeID == "" {
		return invalid("a change of a VM needs the world and the node ID")
	}
	switch m.Action {
	case VMAdmit, VMUpdate:
		if m.Name == "" || m.Project == "" {
			return invalid("the action %s needs a name and a project", m.Action)
		}
	case VMRemove, VMDiscard:
		if m.Name != "" || m.Project != "" {
			return invalid("the action %s has no name and no project", m.Action)
		}
	default:
		return invalid("the action is not admit, update, remove or discard")
	}
	return nil
}

// Validate checks the message.
func (m *VMChanged) Validate() error { return checkID("id", m.ID) }
