package conf

// IsDevelopment returns true if the environment is set to "development" or is empty
func (bc *Bootstrap) IsDevelopment() bool {
	return bc.Environment == "development" || bc.Environment == ""
}

// IsProduction returns true if the environment is set to "production"
func (bc *Bootstrap) IsProduction() bool {
	return bc.Environment == "production"
}

// GetEnvironmentOrDefault returns the environment mode, defaulting to "development" if not set
func (bc *Bootstrap) GetEnvironmentOrDefault() string {
	if bc.Environment == "" {
		return "development"
	}
	return bc.Environment
}