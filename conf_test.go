package conf

import (
	"testing"
)

type MyConfig struct {
	Field1 string
	Field2 string
}

func TestSaveToCurrentDir(t *testing.T) {
	err := WriteConfig("config.toml", MyConfig{"Hey", "hey"})
	if err != nil {
		t.Error(err.Error())
	}
}

func TestLoadConfig(t *testing.T) {
	config := &MyConfig{}
	_, err := LoadConfig("", "config.toml", config)
	if err != nil {
		t.Error(err.Error())
	}
	if !(config.Field1 == "Hey" && config.Field2 == "hey") {
		t.Error("Value of config is:", config)
	}
}

func TestReadFromPath(t *testing.T) {
	config := &MyConfig{}
	err := ReadConfig("config.toml", config)
	if err != nil {
		t.Error(err.Error())
	}
	if !(config.Field1 == "Hey" && config.Field2 == "hey") {
		t.Error("Value of config is:", config)
	}
}

func TestSaveToUserConfigDir(t *testing.T) {
	path, err := PathUserConfigDir("conf-test", "deleteme")
	if err != nil {
		t.Error(err.Error())
	}

	err = WriteConfig(path, MyConfig{"Something", "Else"})
	if err != nil {
		t.Error(err.Error())
	}
}

func TestLoadConfigFromUserConfigDir(t *testing.T) {
	config := &MyConfig{}
	_, err := LoadConfig("conf-test", "deleteme", config)
	if err != nil {
		t.Error(err.Error())
	}
	if !(config.Field1 == "Something" && config.Field2 == "Else") {
		t.Error("Value of config is:", config)
	}
}

// For this test to pass, there must exist a file in:
// Windows: %ProgramData%\conf-test\sys-config.toml
// Linux: /etc/conf-test/sys-config.toml
// It will fail on other platforms
func TestLoadConfigFromSystemConfigDir(t *testing.T) {
	config := &MyConfig{}
	_, err := LoadConfig("conf-test", "sys-config.toml", config)
	if err != nil {
		t.Error(err.Error())
	}
	if !(config.Field1 == "Hey" && config.Field2 == "hey") {
		t.Error("Value of config is:", config)
	}
}
