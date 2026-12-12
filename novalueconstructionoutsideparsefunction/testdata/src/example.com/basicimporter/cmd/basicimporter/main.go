// Command basicimporter is ~/projects/go/basicimporter's main, reduced to
// what this analyzer reads: it builds a config.Config literal from one its
// parse function already gave it.
package main

import (
	"fmt"
	"io"
	"os"

	"example.com/basicimporter/internal/config"
	"other.org/tomlconfig"
)

func run(path string, stdout io.Writer) error {
	effectiveConfig, err := tomlconfig.Load(path, config.Parse)
	if err != nil {
		return err
	}

	var conf = config.Config{ // want `literal of value type config.Config outside its parse function: get it from config.Parse$`
		Server: config.Server{ // want `literal of value type config.Server outside its parse function: get it from a function of package config that calls its parse function$`
			Host: effectiveConfig.Server.Host,
			Port: effectiveConfig.Server.Port,
		},
		Log: config.Log{ // want `literal of value type config.Log outside its parse function`
			Level: effectiveConfig.Log.Level,
		},
	}
	_ = conf

	_, err = fmt.Fprintf(
		stdout,
		"Loaded config: server=%s:%d log-level=%s\n",
		effectiveConfig.Server.Host,
		effectiveConfig.Server.Port,
		effectiveConfig.Log.Level,
	)
	return err
}

func main() {
	if err := run("config.toml", os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "basicimporter:", err)
		os.Exit(1)
	}
}
