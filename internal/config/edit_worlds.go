package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// errNotAdmitted is the finding for a node that the world does not list.
var errNotAdmitted = errors.New("the VM is not admitted in this world")

// AddVM adds an admitted VM at the end of the list of the world (D87, D91).
// Like each edit, it checks the result with [Parse] and keeps all other
// bytes of the file.
func AddVM(data []byte, world string, vm VM) (Edit, error) {
	idx, vmIdx, err := findVM(data, world, vm.NodeID)
	if err != nil {
		return Edit{}, err
	}
	if vmIdx >= 0 {
		return Edit{}, errors.New("the VM is admitted in this world already")
	}
	if err := checkVM(vm); err != nil {
		return Edit{}, err
	}
	item := []string{"- node_id: " + quote(vm.NodeID), "  name: " + quote(vm.Name), "  project: " + quote(vm.Project)}
	return splice(data, func(e *splicer) error { return e.appendVM(idx, item) })
}

// UpdateVM changes the name and the project of an admitted VM.
func UpdateVM(data []byte, world string, vm VM) (Edit, error) {
	idx, vmIdx, err := findVM(data, world, vm.NodeID)
	if err != nil {
		return Edit{}, err
	}
	if vmIdx < 0 {
		return Edit{}, errNotAdmitted
	}
	if err := checkVM(vm); err != nil {
		return Edit{}, err
	}
	return splice(data, func(e *splicer) error {
		_, list, err := e.vms(idx)
		if err != nil {
			return err
		}
		for key, value := range map[string]string{"name": vm.Name, "project": vm.Project} {
			if err := e.setScalar(list.Content[vmIdx], key, value); err != nil {
				return err
			}
		}
		return nil
	})
}

// RemoveVM removes an admitted VM from the list of the world.
func RemoveVM(data []byte, world, nodeID string) (Edit, error) {
	idx, vmIdx, err := findVM(data, world, nodeID)
	if err != nil {
		return Edit{}, err
	}
	if vmIdx < 0 {
		return Edit{}, errNotAdmitted
	}
	return splice(data, func(e *splicer) error {
		key, list, err := e.vms(idx)
		if err != nil {
			return err
		}
		return e.removeListItem(key, list, "vms", vmIdx)
	})
}

// findVM returns the index of the world and the index of the VM in it, or
// -1 for a VM that the world does not list.
func findVM(data []byte, world, nodeID string) (worldIdx, vmIdx int, err error) {
	cfg, err := loadForEdit(data)
	if err != nil {
		return 0, 0, err
	}
	worldIdx = slices.IndexFunc(cfg.Worlds, func(w World) bool { return w.Name == world })
	if worldIdx < 0 {
		return 0, 0, errors.New("the world is not in the list")
	}
	return worldIdx, slices.IndexFunc(cfg.Worlds[worldIdx].VMs, func(v VM) bool { return v.NodeID == nodeID }), nil
}

// checkVM checks the texts of a VM before they go into the file.
func checkVM(vm VM) error {
	if err := ValidNodeID(vm.NodeID); err != nil {
		return fmt.Errorf("the node ID %v", err)
	}
	if err := checkName(vm.Name); err != nil {
		return fmt.Errorf("the name %v", err)
	}
	if err := checkName(vm.Project); err != nil {
		return fmt.Errorf("the project %v", err)
	}
	return nil
}

// world returns the mapping of the world with the index. A world in flow
// style is not edited.
func (s *splicer) world(idx int) (*yaml.Node, error) {
	_, worlds := s.entry("worlds")
	if worlds == nil || worlds.Kind != yaml.SequenceNode || worlds.Style&yaml.FlowStyle != 0 || idx >= len(worlds.Content) {
		return nil, fmt.Errorf(errStyle, "worlds")
	}
	w := worlds.Content[idx]
	if w.Kind != yaml.MappingNode || w.Style&yaml.FlowStyle != 0 || len(w.Content) == 0 {
		return nil, fmt.Errorf(errStyle, "worlds")
	}
	return w, nil
}

// vms returns the key and the list of the VMs of a world.
func (s *splicer) vms(idx int) (key, list *yaml.Node, err error) {
	w, err := s.world(idx)
	if err != nil {
		return nil, nil, err
	}
	key, list = mapEntry(w, "vms")
	if key == nil || list.Kind != yaml.SequenceNode || list.Style&yaml.FlowStyle != 0 {
		return nil, nil, fmt.Errorf(errStyle, "vms")
	}
	return key, list, nil
}

// appendVM adds an item to the VMs of a world. It adds the key if the world
// does not have it.
func (s *splicer) appendVM(idx int, item []string) error {
	w, err := s.world(idx)
	if err != nil {
		return err
	}
	if key, list := mapEntry(w, "vms"); key != nil {
		return s.appendListItem(key, list, "vms", item)
	}
	indent := strings.Repeat(" ", w.Content[0].Column-1)
	s.insertAfter(lastLine(w), append([]string{indent + "vms:"}, indentLines(item, indent+"  ")...))
	return nil
}

// setScalar changes the value of a key of a block mapping. The key and the
// value must be on one line. A comment after the value stays.
func (s *splicer) setScalar(m *yaml.Node, key, value string) error {
	k, v := mapEntry(m, key)
	if k == nil || m.Style&yaml.FlowStyle != 0 || v.Kind != yaml.ScalarNode || v.Line != k.Line {
		return fmt.Errorf(errStyle, key)
	}
	if v.Value == value {
		return nil
	}
	line := regexp.MustCompile(`^(\s*(?:- )?` + regexp.QuoteMeta(key) + `:[ \t]+)(?:"(?:[^"\\]|\\.)*"|'(?:[^']|'')*'|[^"'#\s][^#]*?)([ \t]+#.*|[ \t]*)$`)
	i := k.Line - 1
	parts := line.FindStringSubmatch(s.lines[i])
	if parts == nil {
		return fmt.Errorf(errStyle, key)
	}
	s.lines[i] = parts[1] + quote(value) + parts[2]
	return nil
}
