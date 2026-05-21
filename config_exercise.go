package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Host     string
	Port     int
	Debug    bool
	MaxConns int
}

func LoadConfig() (*Config, error) {
	config := &Config{}
	host := os.Getenv("HOST")
	if host == "" {
		host = "localhost"
	}
	config.Host = host

	portStr := os.Getenv("PORT")
	if portStr == "" {
		config.Port = 8080
	} else {
		port, err := strconv.Atoi(portStr)
		if err != nil {
			return nil, err
		}
		config.Port = port
	}

	debug := os.Getenv("DEBUG")
	config.Debug = debug == "true"

	maxConnsStr := os.Getenv("MAX_CONNS")
	if maxConnsStr == "" {
		config.MaxConns = 1
	} else {
		maxConns, err := strconv.Atoi(maxConnsStr)
		if err != nil {
			return nil, err
		}
		config.MaxConns = maxConns
	}

	return config, nil
}

func (c Config) PrintConfig() error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func (c Config) GetPort() string {
	return fmt.Sprintf(":%d", c.Port)
}
