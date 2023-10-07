/*
For saving struct to dir, use one of the following functions:
c := MyConfig{"Hey", "hey"}
err := SaveToCurrentDir("config", c)
err := SaveToUserConfigDir("MyApp", "config", c)
err := SaveToSystemConfigDir("MyApp", "config", c)
err := WriteConfig("/abs/or/relative/path/config.toml", c)

For loading a config file, use one of the following functions:
c := MyConfig{}
loadPath, err := LoadConfig("MyApp", "config", &c)
err := ReadConfig("/abs/or/relative/path/config.toml", &c)

To get the various standard paths, use these functions:
path := PathCurrentDir("config")
path, err := PathUserConfigDir("MyApp", "config")
path, err := PathSystemConfigDir("MyApp", "config")
*/
package conf
