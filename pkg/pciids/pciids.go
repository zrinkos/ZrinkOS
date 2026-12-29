// Modified by ZrinkOS on 2026-12-29: Moved the pci.ids lookup here from the removed telemetry package. See NOTICE.

// Package pciids reads PCI device names from pci.ids.
package pciids

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// files are where pciutils and hwdata keep the names of PCI devices; the first found is read.
var files = []string{"/usr/share/misc/pci.ids", "/usr/share/hwdata/pci.ids", "/usr/share/pci.ids"}

// Name is the pci.ids name of a device given as sysfs ids ("0x1002", "0x73bf"); "" when unnamed.
func Name(vendor, device string) string {
	return nameAt("/", vendor, device)
}

func nameAt(root, vendor, device string) string {
	id := strings.TrimPrefix(strings.ToLower(vendor), "0x") + ":" + strings.TrimPrefix(strings.ToLower(device), "0x")
	return pciNames(root, []string{id})[id]
}

// word is value with its runs of spaces made one, when it is printable ASCII; cut to 64
// characters. Anything else is "".
func word(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	if value == "" {
		return ""
	}
	for _, r := range value {
		if r < 0x20 || r > 0x7e {
			return ""
		}
	}
	if len(value) > 64 {
		value = strings.TrimSpace(value[:64])
	}
	return value
}

// pciNames reads the names of ids (vendor:device) in the first pci.ids found, stopping once each is
// named or the device classes begin. A vendor line has no tab; a device line has one.
func pciNames(root string, ids []string) map[string]string {
	for _, name := range files {
		file, err := os.Open(filepath.Join(root, name))
		if err != nil {
			continue
		}
		defer file.Close()
		names := map[string]string{}
		vendor := ""
		scanner := bufio.NewScanner(file)
		for scanner.Scan() && len(names) < len(ids) {
			line := strings.TrimRight(scanner.Text(), "\r")
			switch {
			case strings.HasPrefix(line, "C "):
				return names
			case line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "\t\t"):
			case strings.HasPrefix(line, "\t"):
				device, name, ok := strings.Cut(strings.TrimPrefix(line, "\t"), "  ")
				if id := vendor + ":" + device; ok && slices.Contains(ids, id) {
					if w := word(name); w != "" {
						names[id] = w
					}
				}
			default:
				vendor, _, _ = strings.Cut(line, "  ")
			}
		}
		return names
	}
	return nil
}
