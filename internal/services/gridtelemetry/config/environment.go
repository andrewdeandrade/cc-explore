package config

const (
	// EnvironmentDevelopment represents development environment
	EnvironmentDevelopment = "development"
	// EnvironmentProduction represents production environment
	EnvironmentProduction = "production"
)

// IsDevelopment returns true if the environment is set to "development" or is empty
func (bc *Bootstrap) IsDevelopment() bool {
	return bc.Environment == EnvironmentDevelopment || bc.Environment == ""
}

// IsProduction returns true if the environment is set to "production"
func (bc *Bootstrap) IsProduction() bool {
	return bc.Environment == EnvironmentProduction
}

// GetEnvironmentOrDefault returns the environment mode, defaulting to "development" if not set
func (bc *Bootstrap) GetEnvironmentOrDefault() string {
	if bc.Environment == "" {
		return EnvironmentDevelopment
	}
	return bc.Environment
}
