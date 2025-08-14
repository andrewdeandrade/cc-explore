package tenancy

import (
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// TestNameValidator provides validation for test names in snake_case format
type TestNameValidator struct {
	validator *validator.Validate
}

// NewTestNameValidator creates a new test name validator
func NewTestNameValidator() *TestNameValidator {
	validatorInstance := validator.New()

	// Register custom snake_case validation function
	_ = validatorInstance.RegisterValidation("snake_case", validateLowerSnakeCase)

	return &TestNameValidator{
		validator: validatorInstance,
	}
}

// validateLowerSnakeCase validates that a string is in lower_snake_case format
func validateLowerSnakeCase(fl validator.FieldLevel) bool {
	testName := fl.Field().String()
	// Check basic format: starts with letter, only lowercase/numbers/underscore, doesn't end with underscore
	matched, _ := regexp.MatchString(`^[a-z][a-z0-9_]*[a-z0-9]$`, testName)
	if !matched {
		return false
	}

	// Additional check: no consecutive underscores
	if strings.Contains(testName, "__") {
		return false
	}

	return true
}

// ValidateSnakeCase validates that a test name is in proper snake_case format
func (v *TestNameValidator) ValidateSnakeCase(testName string) error {
	type TestNameStruct struct {
		Name string `validate:"required,snake_case"`
	}

	test := TestNameStruct{Name: testName}
	if err := v.validator.Struct(test); err != nil {
		return ErrTestNameInvalid
	}

	return nil
}

// ValidateTestNameSlug validates that a test name slug is in proper format
func ValidateTestNameSlug(testName string) error {
	validator := NewTestNameValidator()
	return validator.ValidateSnakeCase(testName)
}

// ConvertTestNameToSlug converts a Go test function name to snake_case slug
// TestSpatialQueries -> test_spatial_queries
// TestSensorLifecycleHTTP -> test_sensor_lifecycle_http
func ConvertTestNameToSlug(testName string) string {
	// Remove Test prefix if present
	name := strings.TrimPrefix(testName, "Test")

	// Convert to snake_case and add test prefix
	return "test_" + toSnakeCase(name)
}

// toSnakeCase converts CamelCase to snake_case
func toSnakeCase(str string) string {
	// Insert underscore before uppercase letters (except the first one)
	re := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	snake := re.ReplaceAllString(str, `${1}_${2}`)

	// Convert to lowercase
	return strings.ToLower(snake)
}
