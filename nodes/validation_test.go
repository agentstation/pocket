package nodes

import (
	"strings"
	"testing"
)

const (
	fixtureMethod  = "method"
	fixtureMinimum = "minimum"
	fixtureName    = "name"
	fixtureTest    = "test"
)

func TestValidateNodeConfig(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		meta := Metadata{
			Type: fixtureTest,
			ConfigSchema: map[string]interface{}{
				fixtureType: fixtureObject,
				fixtureProperties: map[string]interface{}{
					fixtureMessage: map[string]interface{}{
						fixtureType: fixtureString,
					},
					fixtureCount: map[string]interface{}{
						fixtureType:    fixtureInteger,
						fixtureMinimum: 0,
					},
				},
				fixtureRequired: []string{fixtureMessage},
			},
		}

		config := map[string]interface{}{
			fixtureMessage: "hello",
			fixtureCount:   5,
		}

		err := ValidateNodeConfig(&meta, config)
		if err != nil {
			t.Errorf("Expected valid config, got error: %v", err)
		}
	})

	t.Run("missing required field", func(t *testing.T) {
		meta := Metadata{
			Type: fixtureTest,
			ConfigSchema: map[string]interface{}{
				fixtureType: fixtureObject,
				fixtureProperties: map[string]interface{}{
					fixtureMessage: map[string]interface{}{
						fixtureType: fixtureString,
					},
				},
				fixtureRequired: []string{fixtureMessage},
			},
		}

		config := map[string]interface{}{
			fixtureOther: fixtureValue,
		}

		err := ValidateNodeConfig(&meta, config)
		if err == nil {
			t.Error("Expected validation error for missing required field")
		}
		if !strings.Contains(err.Error(), fixtureMessage) {
			t.Errorf("Expected error to mention 'message', got: %v", err)
		}
	})

	t.Run("invalid type", func(t *testing.T) {
		meta := Metadata{
			Type: fixtureTest,
			ConfigSchema: map[string]interface{}{
				fixtureType: fixtureObject,
				fixtureProperties: map[string]interface{}{
					fixtureCount: map[string]interface{}{
						fixtureType: fixtureInteger,
					},
				},
			},
		}

		config := map[string]interface{}{
			fixtureCount: "not a number",
		}

		err := ValidateNodeConfig(&meta, config)
		if err == nil {
			t.Error("Expected validation error for invalid type")
		}
		if !strings.Contains(err.Error(), fixtureCount) {
			t.Errorf("Expected error to mention 'count', got: %v", err)
		}
	})

	t.Run("enum validation", func(t *testing.T) {
		meta := Metadata{
			Type: fixtureTest,
			ConfigSchema: map[string]interface{}{
				fixtureType: fixtureObject,
				fixtureProperties: map[string]interface{}{
					fixtureMethod: map[string]interface{}{
						fixtureType: fixtureString,
						"enum":      []interface{}{"GET", fixturePOST, "PUT"},
					},
				},
			},
		}

		// Valid enum value
		config := map[string]interface{}{
			fixtureMethod: fixturePOST,
		}
		err := ValidateNodeConfig(&meta, config)
		if err != nil {
			t.Errorf("Expected valid enum value, got error: %v", err)
		}

		// Invalid enum value
		config = map[string]interface{}{
			fixtureMethod: "DELETE",
		}
		err = ValidateNodeConfig(&meta, config)
		if err == nil {
			t.Error("Expected validation error for invalid enum value")
		}
	})

	t.Run("no schema", func(t *testing.T) {
		meta := Metadata{
			Type: fixtureTest,
			// No ConfigSchema
		}

		config := map[string]interface{}{
			"any": fixtureValue,
		}

		err := ValidateNodeConfig(&meta, config)
		if err != nil {
			t.Errorf("Expected no error when schema is not defined, got: %v", err)
		}
	})

	t.Run("additional properties", func(t *testing.T) {
		meta := Metadata{
			Type: fixtureTest,
			ConfigSchema: map[string]interface{}{
				fixtureType: fixtureObject,
				fixtureProperties: map[string]interface{}{
					fixtureName: map[string]interface{}{
						fixtureType: fixtureString,
					},
				},
				"additionalProperties": false,
			},
		}

		config := map[string]interface{}{
			fixtureName: fixtureTest,
			"extra":     "not allowed",
		}

		err := ValidateNodeConfig(&meta, config)
		if err == nil {
			t.Error("Expected validation error for additional properties")
		}
	})
}

func TestEchoNodeValidation(t *testing.T) {
	// Test real node schema validation
	builder := &EchoNodeBuilder{}
	meta := builder.Metadata()

	t.Run("valid echo config", func(t *testing.T) {
		config := map[string]interface{}{
			fixtureMessage: fixtureHelloWorld,
		}

		err := ValidateNodeConfig(&meta, config)
		if err != nil {
			t.Errorf("Expected valid config, got error: %v", err)
		}
	})

	t.Run("empty config with default", func(t *testing.T) {
		config := map[string]interface{}{}

		// Echo node has default message, so empty config is valid
		err := ValidateNodeConfig(&meta, config)
		if err != nil {
			t.Errorf("Expected valid config with default, got error: %v", err)
		}
	})
}

func TestHTTPNodeValidation(t *testing.T) {
	builder := &HTTPNodeBuilder{}
	meta := builder.Metadata()

	t.Run("valid http config", func(t *testing.T) {
		config := map[string]interface{}{
			fixtureUrl:    "https://api.example.com",
			fixtureMethod: fixturePOST,
		}

		err := ValidateNodeConfig(&meta, config)
		if err != nil {
			t.Errorf("Expected valid config, got error: %v", err)
		}
	})

	t.Run("invalid method", func(t *testing.T) {
		config := map[string]interface{}{
			fixtureUrl:    "https://api.example.com",
			fixtureMethod: "INVALID",
		}

		err := ValidateNodeConfig(&meta, config)
		if err == nil {
			t.Error("Expected validation error for invalid method")
		}
	})
}
