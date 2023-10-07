// conf project main.go
package conf

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const fileSuffix = ".toml"

// Tries to read TOML config into v (pointer to struct)
// Paths to check (in order): 1. Current dir, 2. User config dir, 3. System config dir
// Attempts to read file with provided configName + '.toml' suffix
func LoadConfig(appName, configName string, v any) (configPath string, err error) {
	configPath = PathCurrentDir(configName)

	// If config file does not exist in workdir, then look in userConfigDir/appName
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath, err = PathUserConfigDir(appName, configName)
		if err != nil {
			return configPath, err
		}

		// If config file does not exist in userConfigDir, then look in systemConfigDir/appName
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			configPath, err = PathSystemConfigDir(appName, configName)
			if err != nil {
				return configPath, err
			}
		}
	}

	if err := loadToml(configPath, v); err != nil {
		return configPath, err
	}

	return configPath, nil
}

// Read TOML file from a specific path into v
func ReadConfig(configPath string, v any) error {
	return loadToml(configPath, v)
}

// Marshall struct to TOML and write to provided path
// WriteConfig attempts to create dirs, if they do not exist
func WriteConfig(configPath string, v any) error {
	configDir := filepath.Dir(configPath)
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return err
		}
	}
	return saveToml(configPath, v)
}

// Marshall struct to TOML and save in current dir with given name + '.toml' suffix
func SaveToCurrentDir(configName string, v any) error {
	err := WriteConfig(PathCurrentDir(configName), v)
	if err != nil {
		return err
	}

	return nil
}

// Marshall struct to TOML and save in 'user config' dir with given name + '.toml' suffix
func SaveToUserConfigDir(appName, configName string, v any) error {
	path, err := PathUserConfigDir(appName, configName)
	if err != nil {
		return err
	}

	err = WriteConfig(path, v)
	if err != nil {
		return err
	}

	return nil
}

// Marshall struct to TOML and save in 'system config' dir with given name + '.toml' suffix
func SaveToSystemConfigDir(appName, configName string, v any) error {
	path, err := PathSystemConfigDir(appName, configName)
	if err != nil {
		return err
	}

	err = WriteConfig(path, v)
	if err != nil {
		return err
	}

	return nil
}

// Return absolute path to config file in current dir with provided configName
// If current work dir cannot be determined, the configName with '.toml' suffic will be returned
func PathCurrentDir(configName string) (configPath string) {
	if !strings.HasSuffix(configName, fileSuffix) {
		configName = configName + fileSuffix
	}
	if configDir, err := os.Getwd(); err == nil {
		return filepath.Join(configDir, configName)
	}
	return configName
}

// Return absolute path to config file in user config dir with provided configName, or error if it fails
func PathUserConfigDir(appName, configName string) (configPath string, err error) {
	if !strings.HasSuffix(configName, fileSuffix) {
		configName = configName + fileSuffix
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return configDir, err
	}

	return filepath.Join(configDir, appName, configName), nil
}

// Return absolute path to config file in system config dir with provided configName, or error if it fails
func PathSystemConfigDir(appName, configName string) (configPath string, err error) {
	if !strings.HasSuffix(configName, fileSuffix) {
		configName = configName + fileSuffix
	}
	var dir string

	switch runtime.GOOS {
	case "windows":
		dir := os.Getenv("ProgramData")
		if dir == "" {
			return "", errors.New("%ProgramData% is not defined")
		}

	case "darwin", "ios":
		return "", errors.New("Sorry, I do not know where the system config dir is on a mac")

	case "plan9":
		return "", errors.New("Sorry, I do not know where the system config dir is on plan9")

	default: // Linux
		dir = filepath.Join("/etc", appName, configName)
	}

	return dir, nil
}

// Unmarshal TOML file to provided pointer to struct
func loadToml(inputFile string, dest any) error {
	file, err := os.Open(inputFile)
	if err != nil {
		return err
	}

	input, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	if err = toml.Unmarshal(input, dest); err != nil {
		return err
	}

	return nil
}

// Marshal struct to TOML and write to provided path
func saveToml(outputFile string, source any) error {
	b, err := toml.Marshal(source)
	if err != nil {
		return err
	}

	err = os.WriteFile(outputFile, b, 0766)
	if err != nil {
		return err
	}

	return nil
}
