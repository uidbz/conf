package conf

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/pelletier/go-toml/v2"
)

// Tries to read TOML config into v (pointer to struct).
// Paths to check (in order): 1. Current dir, 2. User config dir, 3. System config dir.
// Attempts to read file with provided configFile
func LoadConfig(appName, configFile string, v any) (configPath string, err error) {
	configPath = PathCurrentDir(configFile)

	// If config file does not exist in workdir, then look in userConfigDir/appName
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath, err = PathUserConfigDir(appName, configFile)
		if err != nil {
			return configPath, err
		}

		// If config file does not exist in userConfigDir, then look in systemConfigDir/appName
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			configPath, err = PathSystemConfigDir(appName, configFile)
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

// Read TOML file from a specific path into v.
func ReadConfig(configPath string, v any) error {
	return loadToml(configPath, v)
}

// Marshall struct to TOML and write to provided path.
// WriteConfig attempts to create parent dirs, if they do not exist.
func WriteConfig(configPath string, v any) error {
	configDir := filepath.Dir(configPath)
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return err
		}
	}
	return saveToml(configPath, v)
}

// Marshall struct to TOML and save in current dir with provided configFile
func SaveToCurrentDir(configFile string, v any) error {
	err := WriteConfig(PathCurrentDir(configFile), v)
	if err != nil {
		return err
	}

	return nil
}

// Load Config from currentDir/appName
func LoadFromCurrentDir(configFile string, v any) (configPath string, err error) {
	configPath = PathCurrentDir(configFile)

	if err := loadToml(configPath, v); err != nil {
		return configPath, err
	}

	return configPath, nil
}

// Marshall struct to TOML and save in 'user config' dir with provided configFile
func SaveToUserConfigDir(appName, configFile string, v any) error {
	path, err := PathUserConfigDir(appName, configFile)
	if err != nil {
		return err
	}

	err = WriteConfig(path, v)
	if err != nil {
		return err
	}

	return nil
}

// Load Config from userConfigDir/appName
func LoadFromUserConfigDir(appName, configFile string, v any) (configPath string, err error) {
	configPath, err = PathUserConfigDir(appName, configFile)
	if err != nil {
		return configPath, err
	}

	if err := loadToml(configPath, v); err != nil {
		return configPath, err
	}

	return configPath, nil
}

// Marshall struct to TOML and save in 'system config' dir with provided configFile
func SaveToSystemConfigDir(appName, configFile string, v any) error {
	path, err := PathSystemConfigDir(appName, configFile)
	if err != nil {
		return err
	}

	err = WriteConfig(path, v)
	if err != nil {
		return err
	}

	return nil
}

// Load Config from sytemConfigDir/appName
func LoadFromSytemConfigDir(appName, configFile string, v any) (configPath string, err error) {
	configPath, err = PathUserConfigDir(appName, configFile)
	if err != nil {
		return configPath, err
	}

	if err := loadToml(configPath, v); err != nil {
		return configPath, err
	}

	return configPath, nil
}

// Return absolute path to config file in current dir with provided configFile.
// If current work dir cannot be determined, the configFile will be returned.
func PathCurrentDir(configFile string) (configPath string) {
	if configDir, err := os.Getwd(); err == nil {
		return filepath.Join(configDir, configFile)
	}
	return configFile
}

// Return absolute path to config file in user config dir with provided configFile, or error if it fails.
func PathUserConfigDir(appName, configFile string) (configPath string, err error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return configDir, err
	}

	return filepath.Join(configDir, appName, configFile), nil
}

// Return absolute path to config file in system config dir with provided configFile, or error if it fails.
func PathSystemConfigDir(appName, configFile string) (configPath string, err error) {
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
		dir = filepath.Join("/etc", appName, configFile)
	}

	return dir, nil
}

// Unmarshal TOML file to provided pointer to struct.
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

// Marshal struct to TOML and write to provided path.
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
