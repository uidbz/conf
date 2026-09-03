package conf

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/pelletier/go-toml/v2"
)

// LoadConfig reads a TOML config file into v, which must be a pointer to a struct.
// It searches the following locations and reads the first file that exists:
//
//  1. the current working directory
//  2. appName inside the user config dir
//  3. appName inside the system config dir
//
// The path that was used is returned even when err is non-nil, so callers can
// report which file failed.
func LoadConfig(appName, configFile string, v any) (configPath string, err error) {
	configPath = PathCurrentDir(configFile)

	// Not in the working dir, so try userConfigDir/appName instead.
	if !fileExists(configPath) {
		configPath, err = PathUserConfigDir(appName, configFile)
		if err != nil {
			return configPath, err
		}

		// Not in the user config dir either, so fall back to systemConfigDir/appName.
		if !fileExists(configPath) {
			configPath, err = PathSystemConfigDir(appName, configFile)
			if err != nil {
				return configPath, err
			}
		}
	}

	return configPath, loadToml(configPath, v)
}

// ReadConfig reads the TOML file at configPath into v, which must be a pointer to
// a struct. Use it when the config file lives somewhere the Load functions do not
// look.
func ReadConfig(configPath string, v any) error {
	return loadToml(configPath, v)
}

// WriteConfig marshals v to TOML and writes it to configPath, creating any missing
// parent directories. Use it when the config file should go somewhere the Save
// functions do not write. The file is created with mode 0644.
func WriteConfig(configPath string, v any) error {
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return err
	}

	return saveToml(configPath, v)
}

// SaveToCurrentDir marshals v to TOML and writes it to configFile in the current
// working directory.
func SaveToCurrentDir(configFile string, v any) error {
	return WriteConfig(PathCurrentDir(configFile), v)
}

// LoadFromCurrentDir reads configFile from the current working directory into v,
// which must be a pointer to a struct. The path that was used is returned even
// when err is non-nil.
func LoadFromCurrentDir(configFile string, v any) (configPath string, err error) {
	configPath = PathCurrentDir(configFile)

	return configPath, loadToml(configPath, v)
}

// SaveToUserConfigDir marshals v to TOML and writes it to configFile in the
// appName subdirectory of the user config dir.
func SaveToUserConfigDir(appName, configFile string, v any) error {
	path, err := PathUserConfigDir(appName, configFile)
	if err != nil {
		return err
	}

	return WriteConfig(path, v)
}

// LoadFromUserConfigDir reads configFile from the appName subdirectory of the user
// config dir into v, which must be a pointer to a struct. The path that was used is
// returned even when err is non-nil.
func LoadFromUserConfigDir(appName, configFile string, v any) (configPath string, err error) {
	configPath, err = PathUserConfigDir(appName, configFile)
	if err != nil {
		return configPath, err
	}

	return configPath, loadToml(configPath, v)
}

// SaveToSystemConfigDir marshals v to TOML and writes it to configFile in the
// appName subdirectory of the system config dir. Writing there usually requires
// elevated privileges.
func SaveToSystemConfigDir(appName, configFile string, v any) error {
	path, err := PathSystemConfigDir(appName, configFile)
	if err != nil {
		return err
	}

	return WriteConfig(path, v)
}

// LoadFromSystemConfigDir reads configFile from the appName subdirectory of the
// system config dir into v, which must be a pointer to a struct. The path that was
// used is returned even when err is non-nil.
func LoadFromSystemConfigDir(appName, configFile string, v any) (configPath string, err error) {
	configPath, err = PathSystemConfigDir(appName, configFile)
	if err != nil {
		return configPath, err
	}

	return configPath, loadToml(configPath, v)
}

// PathCurrentDir returns the absolute path to configFile in the current working
// directory. If the working directory cannot be determined, configFile is returned
// unchanged.
func PathCurrentDir(configFile string) (configPath string) {
	if configDir, err := os.Getwd(); err == nil {
		return filepath.Join(configDir, configFile)
	}

	return configFile
}

// PathUserConfigDir returns the path to configFile in the appName subdirectory of
// the user config dir, as reported by os.UserConfigDir.
func PathUserConfigDir(appName, configFile string) (configPath string, err error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return configDir, err
	}

	return filepath.Join(configDir, appName, configFile), nil
}

// PathSystemConfigDir returns the path to configFile in the appName subdirectory of
// the system-wide config dir, which is /etc on Linux and other unix-like systems,
// %ProgramData% on Windows and /Library/Application Support on macOS. It returns an
// error on plan9, and on Windows when %ProgramData% is not set.
func PathSystemConfigDir(appName, configFile string) (configPath string, err error) {
	var dir string

	switch runtime.GOOS {
	case "windows":
		dir = os.Getenv("ProgramData")
		if dir == "" {
			return "", errors.New("conf: %ProgramData% is not defined")
		}

	case "darwin", "ios":
		dir = "/Library/Application Support"

	case "plan9":
		return "", errors.New("conf: system config dir is unknown on plan9")

	default: // Linux and other unix-like systems
		dir = "/etc"
	}

	return filepath.Join(dir, appName, configFile), nil
}

// fileExists reports whether path can be stat'ed. A path that exists but cannot be
// inspected is treated as missing, so callers keep looking elsewhere.
func fileExists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// loadToml unmarshals the TOML file at inputFile into dest.
func loadToml(inputFile string, dest any) error {
	input, err := os.ReadFile(inputFile)
	if err != nil {
		return err
	}

	return toml.Unmarshal(input, dest)
}

// saveToml marshals source to TOML and writes it to outputFile.
func saveToml(outputFile string, source any) error {
	b, err := toml.Marshal(source)
	if err != nil {
		return err
	}

	return os.WriteFile(outputFile, b, 0644)
}
