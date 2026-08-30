## What?
Conf just stores a struct to a TOML file, and have functions to read it again.

## Why this package?
I didn't need anything fancy, but kept rewriting the same kind of read and write functions in various projects -
so finally I have decided to make a small package that I can import.

## Default locations
The 'LoadConfig' function tries to read from (in order):
1. Current dir
2. User config dir
3. System config dir

If you want custom paths, then use the 'ReadConfig' function.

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
	fmt.Println("Config data", config)
}
```
