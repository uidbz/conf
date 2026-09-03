package conf

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type MyConfig struct {
	Field1 string
	Field2 string
}

var want = MyConfig{"Hey", "hey"}

// chdirTemp switches to a fresh temp dir for the duration of the test.
func chdirTemp(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := os.Chdir(orig); err != nil {
			t.Fatal(err)
		}
	})

	// On macOS t.TempDir() lives under a symlinked /var, so resolve it to let
	// tests compare against the path PathCurrentDir reports.
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}

	return resolved
}

func checkEqual(t *testing.T, got MyConfig) {
	t.Helper()

	if got != want {
		t.Errorf("config is %+v, want %+v", got, want)
	}
}

func TestWriteAndReadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")

	if err := WriteConfig(path, want); err != nil {
		t.Fatal(err)
	}

	got := MyConfig{}
	if err := ReadConfig(path, &got); err != nil {
		t.Fatal(err)
	}

	checkEqual(t, got)
}

// WriteConfig is documented to create missing parent dirs.
func TestWriteConfigCreatesParentDirs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "deeper", "config.toml")

	if err := WriteConfig(path, want); err != nil {
		t.Fatal(err)
	}

	got := MyConfig{}
	if err := ReadConfig(path, &got); err != nil {
		t.Fatal(err)
	}

	checkEqual(t, got)
}

func TestWriteConfigFileMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")

	if err := WriteConfig(path, want); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if runtime.GOOS != "windows" && info.Mode().Perm() != 0644 {
		t.Errorf("file mode is %#o, want 0644", info.Mode().Perm())
	}
}

func TestSaveAndLoadFromCurrentDir(t *testing.T) {
	dir := chdirTemp(t)

	if err := SaveToCurrentDir("config.toml", want); err != nil {
		t.Fatal(err)
	}

	got := MyConfig{}
	path, err := LoadFromCurrentDir("config.toml", &got)
	if err != nil {
		t.Fatal(err)
	}

	if path != filepath.Join(dir, "config.toml") {
		t.Errorf("path is %q, want it under %q", path, dir)
	}

	checkEqual(t, got)
}

// LoadConfig prefers the current dir over the user and system config dirs.
func TestLoadConfigPrefersCurrentDir(t *testing.T) {
	dir := chdirTemp(t)

	if err := SaveToCurrentDir("config.toml", want); err != nil {
		t.Fatal(err)
	}

	got := MyConfig{}
	path, err := LoadConfig("conf-test", "config.toml", &got)
	if err != nil {
		t.Fatal(err)
	}

	if path != filepath.Join(dir, "config.toml") {
		t.Errorf("path is %q, want it under %q", path, dir)
	}

	checkEqual(t, got)
}

// userConfigApp returns an app name whose dir is removed when the test ends.
func userConfigApp(t *testing.T) string {
	t.Helper()

	appName := "conf-test-" + t.Name()

	dir, err := PathUserConfigDir(appName, "")
	if err != nil {
		t.Skipf("no user config dir available: %v", err)
	}

	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})

	return appName
}

func TestSaveAndLoadFromUserConfigDir(t *testing.T) {
	// Start somewhere empty so LoadConfig cannot find a config in the working dir.
	chdirTemp(t)

	appName := userConfigApp(t)

	if err := SaveToUserConfigDir(appName, "config.toml", want); err != nil {
		t.Fatal(err)
	}

	wantPath, err := PathUserConfigDir(appName, "config.toml")
	if err != nil {
		t.Fatal(err)
	}

	got := MyConfig{}
	path, err := LoadFromUserConfigDir(appName, "config.toml", &got)
	if err != nil {
		t.Fatal(err)
	}

	if path != wantPath {
		t.Errorf("path is %q, want %q", path, wantPath)
	}

	checkEqual(t, got)

	// LoadConfig should fall through to the user config dir too.
	viaLoadConfig := MyConfig{}
	if _, err := LoadConfig(appName, "config.toml", &viaLoadConfig); err != nil {
		t.Fatal(err)
	}

	checkEqual(t, viaLoadConfig)
}

func TestPathSystemConfigDir(t *testing.T) {
	path, err := PathSystemConfigDir("conf-test", "sys-config.toml")
	if err != nil {
		if runtime.GOOS == "plan9" || runtime.GOOS == "windows" {
			t.Skipf("system config dir unavailable on %s: %v", runtime.GOOS, err)
		}

		t.Fatal(err)
	}

	suffix := filepath.Join("conf-test", "sys-config.toml")
	if !strings.HasSuffix(path, suffix) {
		t.Errorf("path is %q, want it to end in %q", path, suffix)
	}

	if path == suffix {
		t.Errorf("path %q is missing the system config dir prefix", path)
	}
}

// LoadFromSystemConfigDir must resolve under the system config dir, not the user one.
func TestLoadFromSystemConfigDirUsesSystemPath(t *testing.T) {
	sysPath, err := PathSystemConfigDir("conf-test", "sys-config.toml")
	if err != nil {
		t.Skipf("system config dir unavailable on %s: %v", runtime.GOOS, err)
	}

	// The file is not expected to exist; only the resolved path matters here.
	path, _ := LoadFromSystemConfigDir("conf-test", "sys-config.toml", &MyConfig{})
	if path != sysPath {
		t.Errorf("path is %q, want %q", path, sysPath)
	}
}

// This test only runs where the fixture has been created by hand:
// Linux: /etc/conf-test/sys-config.toml
// Windows: %ProgramData%\conf-test\sys-config.toml
// macOS: /Library/Application Support/conf-test/sys-config.toml
func TestLoadConfigFromSystemConfigDir(t *testing.T) {
	chdirTemp(t)

	sysPath, err := PathSystemConfigDir("conf-test", "sys-config.toml")
	if err != nil {
		t.Skipf("system config dir unavailable on %s: %v", runtime.GOOS, err)
	}

	if !fileExists(sysPath) {
		t.Skipf("fixture %s does not exist", sysPath)
	}

	got := MyConfig{}
	if _, err := LoadConfig("conf-test", "sys-config.toml", &got); err != nil {
		t.Fatal(err)
	}

	checkEqual(t, got)
}
