// Modified by ZrinkOS on 2026-12-21: tests for the seeded starter store and no upstream store URLs. See NOTICE.
package writeconf_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestWriteconf(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("Caller")
	}
	script := filepath.Join(filepath.Dir(thisFile), "writeconf.sh")
	root := t.TempDir()
	repo := t.TempDir()
	cmd := exec.Command("bash", script, root, repo)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("writeconf.sh: %v\n%s", err, out)
	}

	run := filepath.Join(root, "run")
	data := filepath.Join(root, "data")
	lib := filepath.Join(root, "lib")
	gateway, err := os.ReadFile(filepath.Join(root, "etc", "gateway.ini"))
	if err != nil {
		t.Fatal(err)
	}
	g := string(gateway)
	for _, want := range []string{
		"port=8081",
		"address=127.0.0.1",
		"httpsport=0",
		"runtimepath=" + run,
	} {
		if !strings.Contains(g, want) {
			t.Errorf("gateway.ini missing %q\n%s", want, g)
		}
	}

	casaos, err := os.ReadFile(filepath.Join(root, "etc", "casaos.conf"))
	if err != nil {
		t.Fatal(err)
	}
	c := string(casaos)
	for _, want := range []string{
		"[common]",
		"RuntimePath=" + run,
		"ManagementRoots=" + data,
	} {
		if !strings.Contains(c, want) {
			t.Errorf("casaos.conf missing %q\n%s", want, c)
		}
	}

	bus, err := os.ReadFile(filepath.Join(root, "etc", "message-bus.conf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bus), "DBPath="+lib) {
		t.Errorf("message-bus.conf DBPath\n%s", bus)
	}
	if strings.Contains(string(bus), "/var/lib/casaos") {
		t.Errorf("message-bus.conf still has /var/lib/casaos\n%s", bus)
	}

	users, err := os.ReadFile(filepath.Join(root, "etc", "user-service.conf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(users), "FirstAdmin=web") {
		t.Errorf("user-service.conf FirstAdmin\n%s", users)
	}

	ls, err := os.ReadFile(filepath.Join(root, "etc", "local-storage.conf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ls), "EnableMergerFS=false") {
		t.Errorf("local-storage.conf EnableMergerFS\n%s", ls)
	}

	am, err := os.ReadFile(filepath.Join(root, "etc", "app-management.conf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(am), "DataPath="+lib) {
		t.Errorf("app-management.conf DataPath\n%s", am)
	}
	if strings.Contains(string(am), "http://") || strings.Contains(string(am), "https://") {
		t.Errorf("app-management.conf still registers remote stores\n%s", am)
	}
	if _, err := os.Stat(filepath.Join(lib, "appstore", "default")); !os.IsNotExist(err) {
		t.Errorf("default store exists without a store source: %v", err)
	}

	appData := filepath.Join(data, "AppData")
	if fi, err := os.Stat(appData); err != nil || !fi.IsDir() {
		t.Errorf("data/AppData: %v", err)
	}
	disksRaw, err := os.ReadFile(filepath.Join(lib, "fake-disks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var disks struct {
		Blockdevices []map[string]any `json:"blockdevices"`
	}
	if err := json.Unmarshal(disksRaw, &disks); err != nil {
		t.Fatal(err)
	}
	if len(disks.Blockdevices) != 2 {
		t.Fatalf("blockdevices %d", len(disks.Blockdevices))
	}
}

func TestWriteconfSeedsDefaultStore(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("Caller")
	}
	script := filepath.Join(filepath.Dir(thisFile), "writeconf.sh")
	root := t.TempDir()
	repo := t.TempDir()
	store := t.TempDir()

	appDir := filepath.Join(store, "Apps", "demo")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "docker-compose.yml"), []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store, "category-list.json"), []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", script, root, repo, store)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("writeconf.sh: %v\n%s", err, out)
	}

	defaultStore := filepath.Join(root, "lib", "appstore", "default")
	for _, want := range []string{
		filepath.Join(defaultStore, "Apps", "demo", "docker-compose.yml"),
		filepath.Join(defaultStore, "category-list.json"),
	} {
		if _, err := os.Stat(want); err != nil {
			t.Errorf("seeded store missing %s: %v", want, err)
		}
	}
}

func TestWriteconfWarnsOnMissingStore(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("Caller")
	}
	script := filepath.Join(filepath.Dir(thisFile), "writeconf.sh")
	root := t.TempDir()
	repo := t.TempDir()
	missing := filepath.Join(root, "no-such-store")

	cmd := exec.Command("bash", script, root, repo, missing)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("writeconf.sh: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "store not found") {
		t.Errorf("expected a warning about the missing store\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "lib", "appstore", "default")); !os.IsNotExist(err) {
		t.Errorf("default store exists for a missing source: %v", err)
	}
}
