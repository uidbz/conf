// conf project doc.go

/*
# Conf is a minimal package that provides functions to read & write a configuration file.
Conf just stores a struct to a TOML file.

# Why this package?
I didn't need anything fancy, but kept rewriting the same kind of read and write functions in various projects -
so finally I have decided to make a small package that I can import.

# Default locations
Currently it tries to read from (in order):
1. Current dir
2. User config dir
3. System config dir
*/
package conf
