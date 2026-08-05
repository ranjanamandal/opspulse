package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ranjanamandal/opspulse/internal/model"
)

// Load reads and validates a JSON configuration file.
func Load(path string) (model.Configuration, error) {
	file, err := os.Open(path)
	if err != nil {
		return model.Configuration{},
			fmt.Errorf("open configuration file: %w", err)
	}
	defer file.Close()

	var cfg model.Configuration

	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&cfg); err != nil {
		return model.Configuration{},
			fmt.Errorf("decode configuration file: %w", err)
	}

	// Confirm that the file contains only one JSON object.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return model.Configuration{},
			fmt.Errorf("configuration must contain one JSON object")
	}

	if err := validate(cfg); err != nil {
		return model.Configuration{}, err
	}

	return cfg, nil
}

func validate(cfg model.Configuration) error {
	if len(cfg.Checks) == 0 {
		return fmt.Errorf(
			"configuration must contain at least one check",
		)
	}

	seenIDs := make(map[string]struct{})

	for index, check := range cfg.Checks {
		if strings.TrimSpace(check.ID) == "" {
			return fmt.Errorf(
				"check at index %d has no id",
				index,
			)
		}

		if _, exists := seenIDs[check.ID]; exists {
			return fmt.Errorf(
				"duplicate check id %q",
				check.ID,
			)
		}

		seenIDs[check.ID] = struct{}{}

		if strings.TrimSpace(check.Name) == "" {
			return fmt.Errorf(
				"check %q has no name",
				check.ID,
			)
		}

		if strings.TrimSpace(check.Component) == "" {
			return fmt.Errorf(
				"check %q has no component",
				check.ID,
			)
		}

		switch check.Type {
		case "threshold":
			if strings.TrimSpace(check.Metric) == "" {
				return fmt.Errorf(
					"threshold check %q has no metric",
					check.ID,
				)
			}

			if check.CriticalThreshold <= check.WarningThreshold {
				return fmt.Errorf(
					"check %q must have a critical threshold "+
						"greater than its warning threshold",
					check.ID,
				)
			}

		case "status":
			if strings.TrimSpace(check.ActualStatus) == "" ||
				strings.TrimSpace(check.ExpectedStatus) == "" {
				return fmt.Errorf(
					"status check %q requires actual_status "+
						"and expected_status",
					check.ID,
				)
			}

		default:
			return fmt.Errorf(
				"check %q has unsupported type %q",
				check.ID,
				check.Type,
			)
		}
	}

	return nil
}
