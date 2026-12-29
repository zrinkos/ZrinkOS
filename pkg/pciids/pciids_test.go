// Modified by ZrinkOS on 2026-12-29: Tests for the pci.ids lookup moved from the removed telemetry package. See NOTICE.

package pciids

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writePCIIDs(t *testing.T, root string) {
	t.Helper()
	data, err := os.ReadFile("testdata/pci.ids")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "/usr/share/misc/pci.ids"), string(data))
}

func TestNameReadsPCIIDs(t *testing.T) {
	root := t.TempDir()
	writePCIIDs(t, root)
	for _, tc := range []struct{ vendor, device, want string }{
		{"0x10DE", "0x2504", "GA106 [GeForce RTX 3060 Lite Hash Rate]"},
		{"0x8086", "0x46d1", "Alder Lake-N [UHD Graphics]"},
		{"0x8086", "0x0d26", "Crystal Well Integrated Graphics Controller"},
		{"0x1a03", "0x2000", ""},
	} {
		if got := nameAt(root, tc.vendor, tc.device); got != tc.want {
			t.Errorf("nameAt(%q, %q) = %q, want %q", tc.vendor, tc.device, got, tc.want)
		}
	}
}

func TestNameIsEmptyWithoutPCIIDs(t *testing.T) {
	if got := nameAt(t.TempDir(), "0x10DE", "0x2504"); got != "" {
		t.Fatalf("nameAt() without pci.ids = %q, want empty", got)
	}
}

func TestNameLeavesOutANonPrintableName(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "/usr/share/misc/pci.ids"), "1234  Vendor\n\t0001  Bad\x01Name\n\t0002  Good Name\n")
	if got := nameAt(root, "0x1234", "0x0001"); got != "" {
		t.Errorf("non-printable name = %q, want empty", got)
	}
	if got := nameAt(root, "0x1234", "0x0002"); got != "Good Name" {
		t.Errorf("printable name = %q, want Good Name", got)
	}
}
