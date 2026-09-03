/*
Package conf stores a struct in a TOML config file and reads it back again.

Encoding and decoding is done by github.com/pelletier/go-toml/v2, so the usual
`toml:"..."` struct tags apply. Every load function takes a pointer to a struct;
every save function takes the struct or a pointer to it.

To load a config file, use one of:

	LoadConfig              // search current dir, then user config dir, then system config dir
	ReadConfig              // read one specific path
	LoadFromCurrentDir      // read from the current working dir
	LoadFromUserConfigDir   // read from appName in the user config dir
	LoadFromSystemConfigDir // read from appName in the system config dir

To save a struct, use one of:

	WriteConfig            // write to one specific path, creating parent dirs
	SaveToCurrentDir       // write to the current working dir
	SaveToUserConfigDir    // write to appName in the user config dir
	SaveToSystemConfigDir  // write to appName in the system config dir

To resolve the standard paths without touching the file system, use:

	PathCurrentDir
	PathUserConfigDir
	PathSystemConfigDir

A short example:

	type MyConfig struct {
		Field1 string
		Field2 string
	}

	func main() {
		if err := conf.SaveToUserConfigDir("MyApp", "config.toml", MyConfig{"Hey", "hey"}); err != nil {
			panic(err)
		}

		config := MyConfig{}
		loadPath, err := conf.LoadConfig("MyApp", "config.toml", &config)
		if err != nil {
			panic(err)
		}

		fmt.Println("Loaded config from:", loadPath)
		fmt.Println("Config data:", config)
	}
*/
package conf
