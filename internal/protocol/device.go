package protocol

// Message types of the admin socket for the devices that approve (D108,
// D120). No message holds the code or the auth key of an enrolment.
const (
	// TypeDeviceEnrol starts the enrolment of a device on the Mac.
	TypeDeviceEnrol Type = "device_enrol"
	// TypeDeviceEnrolled is the answer to device_enrol.
	TypeDeviceEnrolled Type = "device_enrolled"
	// TypeDevicesList asks for the devices.
	TypeDevicesList Type = "devices_list"
	// TypeDevices is the answer to devices_list.
	TypeDevices Type = "devices"
	// TypeDeviceRemove removes a device.
	TypeDeviceRemove Type = "device_remove"
	// TypeDeviceRemoved is the answer to device_remove.
	TypeDeviceRemoved Type = "device_removed"
)

// DeviceEnrol starts an enrolment. The message alone opens nothing: the
// human confirms with Touch ID. The answer comes at the end of the
// enrolment. The end of the connection ends the enrolment.
type DeviceEnrol struct {
	Header
	// ID is the correlation ID.
	ID string `json:"id"`
}

// DeviceEnrolled is the answer to [DeviceEnrol].
type DeviceEnrolled struct {
	Header
	// ID is the correlation ID of the request.
	ID string `json:"id"`
	// Device is the new device.
	Device DeviceEntry `json:"device"`
}

// DeviceEntry is one device of the list.
type DeviceEntry struct {
	// Name is the name that the human gave to the device.
	Name string `json:"name"`
	// NodeID is the stable ID of the node of the app.
	NodeID string `json:"node_id"`
	// Fingerprint covers both public keys of the device.
	Fingerprint string `json:"fingerprint"`
	// ConfirmedWith is "touch_id", or "none" for a test with the fake
	// backend (D109).
	ConfirmedWith string `json:"confirmed_with"`
}

// DevicesList asks for the confirmed devices.
type DevicesList struct {
	Header
	// ID is the correlation ID.
	ID string `json:"id"`
}

// Devices is the answer to [DevicesList].
type Devices struct {
	Header
	// ID is the correlation ID of the request.
	ID string `json:"id"`
	// Devices lists the confirmed devices.
	Devices []DeviceEntry `json:"devices"`
}

// DeviceRemove removes a device (D120).
type DeviceRemove struct {
	Header
	// ID is the correlation ID.
	ID string `json:"id"`
	// Name is the name of the device.
	Name string `json:"name"`
}

// DeviceRemoved is the answer to [DeviceRemove]. The device is out in each
// case.
type DeviceRemoved struct {
	Header
	// ID is the correlation ID of the request.
	ID string `json:"id"`
	// EndedGrants is the number of grants that the device approved and that
	// ended with it.
	EndedGrants int `json:"ended_grants"`
	// Finding is set if the configuration file still names the device. The
	// human then removes it from the file, or the next start accepts it.
	Finding string `json:"finding,omitempty"`
}

// MessageType returns [TypeDeviceEnrol].
func (*DeviceEnrol) MessageType() Type { return TypeDeviceEnrol }

// MessageType returns [TypeDeviceEnrolled].
func (*DeviceEnrolled) MessageType() Type { return TypeDeviceEnrolled }

// MessageType returns [TypeDevicesList].
func (*DevicesList) MessageType() Type { return TypeDevicesList }

// MessageType returns [TypeDevices].
func (*Devices) MessageType() Type { return TypeDevices }

// MessageType returns [TypeDeviceRemove].
func (*DeviceRemove) MessageType() Type { return TypeDeviceRemove }

// MessageType returns [TypeDeviceRemoved].
func (*DeviceRemoved) MessageType() Type { return TypeDeviceRemoved }

// Validate checks the message.
func (m *DeviceEnrol) Validate() error { return checkID("id", m.ID) }

// Validate checks the message.
func (m *DeviceEnrolled) Validate() error {
	return firstError(checkID("id", m.ID), m.Device.validate())
}

func (d DeviceEntry) validate() error {
	if d.Name == "" || d.NodeID == "" || d.Fingerprint == "" {
		return invalid("a device needs a name, a node ID and a fingerprint")
	}
	return firstError(
		checkText("name", d.Name, MaxClaimLength, false),
		checkText("node_id", d.NodeID, maxNodeID, false),
		checkText("fingerprint", d.Fingerprint, MaxClaimLength, false),
		checkText("confirmed_with", d.ConfirmedWith, MaxClaimLength, false),
	)
}

// Validate checks the message.
func (m *DevicesList) Validate() error { return checkID("id", m.ID) }

// Validate checks the message.
func (m *Devices) Validate() error {
	if err := checkID("id", m.ID); err != nil {
		return err
	}
	for _, d := range m.Devices {
		if err := d.validate(); err != nil {
			return err
		}
	}
	return nil
}

// Validate checks the message.
func (m *DeviceRemove) Validate() error {
	if m.Name == "" {
		return invalid("the name of the device is necessary")
	}
	return firstError(checkID("id", m.ID), checkText("name", m.Name, MaxClaimLength, false))
}

// Validate checks the message.
func (m *DeviceRemoved) Validate() error {
	return firstError(checkID("id", m.ID), checkText("finding", m.Finding, MaxClaimLength, true))
}
