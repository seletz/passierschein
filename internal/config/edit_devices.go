package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

const deviceKeyName = "device_approval"

// flowEmpty matches the line of a section that has the value {}.
var flowEmpty = regexp.MustCompile(`^(device_approval:)[ \t]*\{\s*\}[ \t]*(#.*)?$`)

// AddDevice adds a confirmed device at the end of the list (D91, D108).
// Like each edit, it checks the result with [Parse] and keeps all other
// bytes of the file. The file must have the section device_approval.
func AddDevice(data []byte, d Device) (Edit, error) {
	cfg, err := loadForEdit(data)
	if err != nil {
		return Edit{}, err
	}
	if cfg.DeviceApproval == nil {
		return Edit{}, errors.New("the file has no section device_approval")
	}
	if err := ValidDeviceName(d.Name); err != nil {
		return Edit{}, err
	}
	key := func(b []byte) string { return quote(base64.StdEncoding.EncodeToString(b)) }
	item := []string{
		"- name: " + quote(d.Name), "  node_id: " + quote(d.NodeID), "  key: " + key(d.Key),
		"  plain_key: " + key(d.PlainKey), "  confirmed_with: " + quote(string(d.ConfirmedWith)),
	}
	return splice(data, func(e *splicer) error { return e.appendDevice(item) })
}

// ValidDeviceName checks the name that the human gives to a device.
func ValidDeviceName(name string) error {
	if err := checkName(name); err != nil {
		return fmt.Errorf("the name %v", err)
	}
	return nil
}

// RemoveDevice removes a device from the list (D120).
func RemoveDevice(data []byte, name string) (Edit, error) {
	cfg, err := loadForEdit(data)
	if err != nil {
		return Edit{}, err
	}
	idx := -1
	if cfg.DeviceApproval != nil {
		idx = slices.IndexFunc(cfg.DeviceApproval.Devices, func(d Device) bool { return d.Name == name })
	}
	if idx < 0 {
		return Edit{}, errors.New("the device is not in the list")
	}
	return splice(data, func(e *splicer) error {
		_, section := e.entry(deviceKeyName)
		key, list := mapEntry(section, "devices")
		if key == nil || list.Kind != yaml.SequenceNode || list.Style&yaml.FlowStyle != 0 {
			return fmt.Errorf(errStyle, "devices")
		}
		return e.removeListItem(key, list, "devices", idx)
	})
}

// appendDevice adds an item to the list of the devices. It adds the key
// "devices" if the section does not have it.
func (s *splicer) appendDevice(item []string) error {
	k, section := s.entry(deviceKeyName)
	if k == nil || section.Kind != yaml.MappingNode {
		return fmt.Errorf(errStyle, deviceKeyName)
	}
	if key, list := mapEntry(section, "devices"); key != nil {
		return s.appendListItem(key, list, "devices", item)
	}
	after, indent := lastLine(section), "  "
	if len(section.Content) == 0 {
		m := flowEmpty.FindStringSubmatch(s.lines[k.Line-1])
		if m == nil {
			return fmt.Errorf(errStyle, deviceKeyName)
		}
		s.lines[k.Line-1] = m[1]
		if m[2] != "" {
			s.lines[k.Line-1] += " " + m[2]
		}
		after = k.Line
	} else if section.Style&yaml.FlowStyle != 0 {
		return fmt.Errorf(errStyle, deviceKeyName)
	} else {
		indent = strings.Repeat(" ", section.Content[0].Column-1)
	}
	s.insertAfter(after, append([]string{indent + "devices:"}, indentLines(item, indent+"  ")...))
	return nil
}
