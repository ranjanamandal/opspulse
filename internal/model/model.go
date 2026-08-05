package model

// HealthCheck defines one synthetic operational health check.
type HealthCheck struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Component         string  `json:"component"`
	Type              string  `json:"type"`
	Metric            string  `json:"metric,omitempty"`
	Value             float64 `json:"value,omitempty"`
	WarningThreshold  float64 `json:"warning_threshold,omitempty"`
	CriticalThreshold float64 `json:"critical_threshold,omitempty"`
	ActualStatus      string  `json:"actual_status,omitempty"`
	ExpectedStatus    string  `json:"expected_status,omitempty"`
}

// Configuration represents the entire configuration file.
type Configuration struct {
	Checks []HealthCheck `json:"checks"`
}
