## What?
Conf just stores a struct to a TOML file, and have functions to read it again.

## Why this package?
I didn't need anything fancy, but kept rewriting the same kind of read and write functions in various projects -
so finally I have decided to make a small package that I can import.

## Default locations
Currently it tries to read from (in order):
1. Current dir
2. User config dir
3. System config dir

## Documentation
[https://pkg.go.dev/git.sr.ht/~uid/conf](https://pkg.go.dev/git.sr.ht/~uid/conf)

## Bugs, feature requests, etc.
[https://todo.sr.ht/~uid/conf](https://todo.sr.ht/~uid/conf)

## Import
```
import (
	"git.sr.ht/~uid/conf"
)
```

## Usage
```
package main

import (
	"fmt"

	"git.sr.ht/~uid/conf"
)

type MyConfig struct {
	Field1 string
	Field2 string
}

func main() {
	err := conf.SaveToUserConfigDir("MyApp", "config", MyConfig{"Hey", "hey"})
	if err != nil {
		panic(err)
	}

	config := MyConfig{}
	loadPath, err := conf.LoadConfig("MyApp", "config", &config)
	if err != nil {
		panic(err)
	}

	fmt.Println("Loaded config from:", loadPath)
	fmt.Println("Config data", config)
}
```
