## What?
Conf stores a struct in a TOML file, and provides functions to read it back again.

## Why this package?
I didn't need anything fancy, but kept rewriting the same kind of read and write functions in various projects -
so finally I have decided to make a small package that I can import.

## Default locations
The 'LoadConfig' function tries to read from (in order):
1. Current dir
2. User config dir, in a subdirectory named after your app
3. System config dir, in a subdirectory named after your app

If you want a custom path, use 'ReadConfig' to read and 'WriteConfig' to write.
To always target one specific location, use the 'LoadFrom...' and 'SaveTo...' functions.

The user config dir is whatever `os.UserConfigDir` reports, and the system config dir is:

| Platform                  | System config dir            |
| ------------------------- | ---------------------------- |
| Linux and other unix-like | `/etc`                       |
| Windows                   | `%ProgramData%`              |
| macOS                     | `/Library/Application Support` |
| plan9                     | not supported                |

## Documentation
[https://pkg.go.dev/github.com/uidbz/conf](https://pkg.go.dev/github.com/uidbz/conf)

## Bugs, feature requests, etc.
[https://github.com/uidbz/conf/issues](https://github.com/uidbz/conf/issues)

## Import
```golang
import (
	"github.com/uidbz/conf"
)
```

## Usage
```golang
package main

import (
	"fmt"

	"github.com/uidbz/conf"
)

type MyConfig struct {
	Field1 string
	Field2 string
}

func main() {
	err := conf.SaveToUserConfigDir("MyApp", "config.toml", MyConfig{"Hey", "hey"})
	if err != nil {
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
```
