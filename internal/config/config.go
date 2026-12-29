// Package config declares every environment variable Mikoshi reads.
//
// It is the only package that knows variable names. The environment reference
// in the docs and the .env.example file are generated from Variables.
package config

import (
	"fmt"
	"strconv"
)

// Variable describes one environment variable.
type Variable struct {
	Name        string
	Default     string
	Description string
}

var port = Variable{
	Name:        "PORT",
	Default:     "8080",
	Description: "TCP port the server listens on.",
}

var databaseURL = Variable{
	Name:        "DATABASE_URL",
	Default:     "postgres://mikoshi@localhost:5480/mikoshi",
	Description: "Address of the Postgres database. The default is the one that `make db` starts. Only `mikoshi migrate` uses it for now.",
}

// Variables lists every environment variable Mikoshi reads.
func Variables() []Variable {
	return []Variable{port, databaseURL}
}

// Config holds the parsed environment.
type Config struct {
	Port        uint16
	DatabaseURL string
}

// Load reads the configuration through getenv, usually os.Getenv.
func Load(getenv func(string) string) (Config, error) {
	parsedPort, err := strconv.ParseUint(port.value(getenv), 10, 16)
	if err != nil || parsedPort == 0 {
		return Config{}, fmt.Errorf("%s must be a port number between 1 and 65535", port.Name)
	}
	return Config{Port: uint16(parsedPort), DatabaseURL: databaseURL.value(getenv)}, nil
}

func (v Variable) value(getenv func(string) string) string {
	if value := getenv(v.Name); value != "" {
		return value
	}
	return v.Default
}
