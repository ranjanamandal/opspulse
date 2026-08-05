package main

import (
	"fmt"
	"log"

	"github.com/ranjanamandal/opspulse/internal/config"
)

func main() {
	const configPath = "configs/sample.json"

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	fmt.Printf(
		"Loaded %d health checks from %s\n",
		len(cfg.Checks),
		configPath,
	)

	for _, check := range cfg.Checks {
		fmt.Printf(
			"- ID: %s | Type: %s | Component: %s\n",
			check.ID,
			check.Type,
			check.Component,
		)
	}
}
