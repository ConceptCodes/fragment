package websocket

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// ValidationError represents a schema validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error implements the error interface
func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidationResult contains validation results
type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Errors []ValidationError `json:"errors,omitempty"`
}

// SchemaValidator handles JSON schema validation for WebSocket messages
type SchemaValidator struct {
	schemas map[string]map[string]interface{}
}

// NewSchemaValidator creates a new schema validator instance
func NewSchemaValidator() *SchemaValidator {
	sv := &SchemaValidator{
		schemas: make(map[string]map[string]interface{}),
	}
	sv.initializeSchemas()
	return sv
}

// initializeSchemas defines JSON schemas for all message types
func (sv *SchemaValidator) initializeSchemas() {
	// Schema for "init" messages
	sv.schemas["init"] = map[string]interface{}{
		"type":     "object",
		"required": []string{"type", "session_id"},
		"properties": map[string]interface{}{
			"type": map[string]interface{}{
				"type": "string",
				"enum": []string{"init"},
			},
			"session_id": map[string]interface{}{
				"type":      "string",
				"minLength": 1,
			},
			"username": map[string]interface{}{
				"type": "string",
			},
			"timestamp": map[string]interface{}{
				"type": "integer",
			},
		},
		"additionalProperties": false,
	}

	// Schema for "chat" messages
	sv.schemas["chat"] = map[string]interface{}{
		"type":     "object",
		"required": []string{"type", "session_id", "username", "data"},
		"properties": map[string]interface{}{
			"type": map[string]interface{}{
				"type": "string",
				"enum": []string{"chat"},
			},
			"session_id": map[string]interface{}{
				"type":      "string",
				"minLength": 1,
			},
			"username": map[string]interface{}{
				"type":      "string",
				"minLength": 1,
			},
			"data": map[string]interface{}{
				"type":      "string",
				"minLength": 1,
			},
			"timestamp": map[string]interface{}{
				"type": "integer",
			},
		},
		"additionalProperties": false,
	}

	// Schema for "code" messages
	sv.schemas["code"] = map[string]interface{}{
		"type":     "object",
		"required": []string{"type", "session_id", "data"},
		"properties": map[string]interface{}{
			"type": map[string]interface{}{
				"type": "string",
				"enum": []string{"code"},
			},
			"session_id": map[string]interface{}{
				"type":      "string",
				"minLength": 1,
			},
			"username": map[string]interface{}{
				"type": "string",
			},
			"data": map[string]interface{}{
				"type": "string",
			},
			"language": map[string]interface{}{
				"type": "string",
			},
			"timestamp": map[string]interface{}{
				"type": "integer",
			},
		},
		"additionalProperties": false,
	}

	// Schema for "execution" messages
	sv.schemas["execution"] = map[string]interface{}{
		"type":     "object",
		"required": []string{"type", "session_id"},
		"properties": map[string]interface{}{
			"type": map[string]interface{}{
				"type": "string",
				"enum": []string{"execution"},
			},
			"session_id": map[string]interface{}{
				"type":      "string",
				"minLength": 1,
			},
			"username": map[string]interface{}{
				"type": "string",
			},
			"data": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"command": map[string]interface{}{
						"type": "string",
					},
					"args": map[string]interface{}{
						"type": "array",
						"items": map[string]interface{}{
							"type": "string",
						},
					},
				},
			},
			"timestamp": map[string]interface{}{
				"type": "integer",
			},
		},
		"additionalProperties": false,
	}

	// Schema for "user_count" messages
	sv.schemas["user_count"] = map[string]interface{}{
		"type":     "object",
		"required": []string{"type", "session_id"},
		"properties": map[string]interface{}{
			"type": map[string]interface{}{
				"type": "string",
				"enum": []string{"user_count"},
			},
			"session_id": map[string]interface{}{
				"type":      "string",
				"minLength": 1,
			},
			"timestamp": map[string]interface{}{
				"type": "integer",
			},
		},
		"additionalProperties": false,
	}

	// Schema for "leave" messages
	sv.schemas["leave"] = map[string]interface{}{
		"type":     "object",
		"required": []string{"type", "session_id"},
		"properties": map[string]interface{}{
			"type": map[string]interface{}{
				"type": "string",
				"enum": []string{"leave"},
			},
			"session_id": map[string]interface{}{
				"type":      "string",
				"minLength": 1,
			},
			"username": map[string]interface{}{
				"type": "string",
			},
			"timestamp": map[string]interface{}{
				"type": "integer",
			},
		},
		"additionalProperties": false,
	}

	// Schema for "file_tree" messages
	sv.schemas["file_tree"] = map[string]interface{}{
		"type":     "object",
		"required": []string{"type", "session_id", "data"},
		"properties": map[string]interface{}{
			"type": map[string]interface{}{
				"type": "string",
				"enum": []string{"file_tree"},
			},
			"session_id": map[string]interface{}{
				"type":      "string",
				"minLength": 1,
			},
			"username": map[string]interface{}{
				"type": "string",
			},
			"data": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"action": map[string]interface{}{
						"type": "string",
						"enum": []string{"create", "update", "delete", "move"},
					},
					"path": map[string]interface{}{
						"type": "string",
					},
					"name": map[string]interface{}{
						"type": "string",
					},
					"parent_path": map[string]interface{}{
						"type": "string",
					},
					"content": map[string]interface{}{
						"type": "string",
					},
					"old_path": map[string]interface{}{
						"type": "string",
					},
					"is_directory": map[string]interface{}{
						"type": "boolean",
					},
					"is_folder": map[string]interface{}{
						"type": "boolean",
					},
				},
			},
			"timestamp": map[string]interface{}{
				"type": "integer",
			},
		},
		"additionalProperties": false,
	}

	// Schema for "ide_state" messages
	sv.schemas["ide_state"] = map[string]interface{}{
		"type":     "object",
		"required": []string{"type", "session_id", "data"},
		"properties": map[string]interface{}{
			"type": map[string]interface{}{
				"type": "string",
				"enum": []string{"ide_state"},
			},
			"session_id": map[string]interface{}{
				"type":      "string",
				"minLength": 1,
			},
			"username": map[string]interface{}{
				"type": "string",
			},
			"data": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"action": map[string]interface{}{
						"type": "string",
						"enum": []string{"cursor", "selection", "scroll", "focus"},
					},
					"file": map[string]interface{}{
						"type": "string",
					},
					"line": map[string]interface{}{
						"type": "integer",
					},
					"column": map[string]interface{}{
						"type": "integer",
					},
					"selection_start": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"line": map[string]interface{}{
								"type": "integer",
							},
							"column": map[string]interface{}{
								"type": "integer",
							},
						},
					},
					"selection_end": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"line": map[string]interface{}{
								"type": "integer",
							},
							"column": map[string]interface{}{
								"type": "integer",
							},
						},
					},
					"scroll_line": map[string]interface{}{
						"type": "integer",
					},
					"focused_file": map[string]interface{}{
						"type": "string",
					},
				},
			},
			"timestamp": map[string]interface{}{
				"type": "integer",
			},
		},
		"additionalProperties": false,
	}
}

// ValidateMessage validates a WebSocket message against its schema
func (sv *SchemaValidator) ValidateMessage(message Message) ValidationResult {
	// Check if message type is known
	schema, exists := sv.schemas[message.Type]
	if !exists {
		return ValidationResult{
			Valid: false,
			Errors: []ValidationError{
				{
					Field:   "type",
					Message: fmt.Sprintf("Unknown message type: %s", message.Type),
				},
			},
		}
	}

	// Convert message to map for validation
	messageMap := sv.messageToMap(message)
	return sv.validateAgainstSchema(messageMap, schema)
}

// ValidateRawMessage validates raw JSON data against a message type schema
func (sv *SchemaValidator) ValidateRawMessage(rawData []byte, messageType string) ValidationResult {
	// Check if message type is known
	schema, exists := sv.schemas[messageType]
	if !exists {
		return ValidationResult{
			Valid: false,
			Errors: []ValidationError{
				{
					Field:   "type",
					Message: fmt.Sprintf("Unknown message type: %s", messageType),
				},
			},
		}
	}

	// Parse raw JSON
	var data map[string]interface{}
	if err := json.Unmarshal(rawData, &data); err != nil {
		return ValidationResult{
			Valid: false,
			Errors: []ValidationError{
				{
					Field:   "json",
					Message: fmt.Sprintf("Invalid JSON: %v", err),
				},
			},
		}
	}

	return sv.validateAgainstSchema(data, schema)
}

// messageToMap converts a Message struct to a map[string]interface{}
func (sv *SchemaValidator) messageToMap(message Message) map[string]interface{} {
	result := map[string]interface{}{
		"type":       message.Type,
		"session_id": message.SessionID,
	}

	// Get the schema for this message type to determine which fields are required
	schema, exists := sv.schemas[message.Type]
	if !exists {
		// If schema doesn't exist, include all non-zero fields
		if message.Username != "" {
			result["username"] = message.Username
		}
		if message.Data != nil {
			result["data"] = message.Data
		}
		if message.Language != "" {
			result["language"] = message.Language
		}
		if message.Timestamp != 0 {
			result["timestamp"] = message.Timestamp
		}
		return result
	}

	// Get required fields from schema
	requiredFields := make(map[string]bool)
	if required, ok := schema["required"].([]string); ok {
		for _, reqField := range required {
			requiredFields[reqField] = true
		}
	} else if required, ok := schema["required"].([]interface{}); ok {
		// Fallback for mixed type arrays
		for _, reqField := range required {
			if fieldName, ok := reqField.(string); ok {
				requiredFields[fieldName] = true
			}
		}
	}

	// Always include required fields (even if empty) for validation
	if requiredFields["username"] {
		result["username"] = message.Username
	} else if message.Username != "" {
		result["username"] = message.Username
	}

	if requiredFields["data"] {
		result["data"] = message.Data
	} else if message.Data != nil {
		result["data"] = message.Data
	}

	if requiredFields["language"] {
		result["language"] = message.Language
	} else if message.Language != "" {
		result["language"] = message.Language
	}

	if requiredFields["timestamp"] {
		result["timestamp"] = message.Timestamp
	} else if message.Timestamp != 0 {
		result["timestamp"] = message.Timestamp
	}

	return result
}

// validateAgainstSchema performs the actual validation against a schema
func (sv *SchemaValidator) validateAgainstSchema(data map[string]interface{}, schema map[string]interface{}) ValidationResult {
	var errors []ValidationError

	// Check if it's an object
	if schemaType, ok := schema["type"].(string); ok && schemaType == "object" {
		// Check required fields
		if required, ok := schema["required"].([]string); ok {
			for _, reqField := range required {
				if _, exists := data[reqField]; !exists {
					errors = append(errors, ValidationError{
						Field:   reqField,
						Message: "Missing required field",
					})
				}
			}
		} else if required, ok := schema["required"].([]interface{}); ok {
			// Fallback for mixed type arrays
			for _, reqField := range required {
				if fieldName, ok := reqField.(string); ok {
					if _, exists := data[fieldName]; !exists {
						errors = append(errors, ValidationError{
							Field:   fieldName,
							Message: "Missing required field",
						})
					}
				}
			}
		}

		// Check properties
		if properties, ok := schema["properties"].(map[string]interface{}); ok {
			for fieldName, fieldSchema := range properties {
				if value, exists := data[fieldName]; exists {
					if fieldErrs := sv.validateField(fieldName, value, fieldSchema.(map[string]interface{})); len(fieldErrs) > 0 {
						errors = append(errors, fieldErrs...)
					}
				}
			}
		}

		// Check additional properties
		if additionalProps, ok := schema["additionalProperties"].(bool); ok && !additionalProps {
			allowedFields := make(map[string]bool)
			if properties, ok := schema["properties"].(map[string]interface{}); ok {
				for fieldName := range properties {
					allowedFields[fieldName] = true
				}
			}

			for fieldName := range data {
				if !allowedFields[fieldName] {
					errors = append(errors, ValidationError{
						Field:   fieldName,
						Message: "Additional property not allowed",
					})
				}
			}
		}
	}

	return ValidationResult{
		Valid:  len(errors) == 0,
		Errors: errors,
	}
}

// validateField validates a single field against its schema
func (sv *SchemaValidator) validateField(fieldName string, value interface{}, fieldSchema map[string]interface{}) []ValidationError {
	var errors []ValidationError

	// Check type
	if expectedType, ok := fieldSchema["type"].(string); ok {
		if !sv.validateType(value, expectedType) {
			errors = append(errors, ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Expected type %s, got %T", expectedType, value),
			})
			return errors // Type error is critical, don't check further
		}
	}

	// Check enum
	if enumValues, ok := fieldSchema["enum"].([]string); ok {
		// Convert []string to []interface{} for validateEnum
		enumInterface := make([]interface{}, len(enumValues))
		for i, val := range enumValues {
			enumInterface[i] = val
		}
		if !sv.validateEnum(value, enumInterface) {
			errors = append(errors, ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Value must be one of: %v", enumValues),
			})
		}
	} else if enumValues, ok := fieldSchema["enum"].([]interface{}); ok {
		// Fallback for mixed type arrays
		if !sv.validateEnum(value, enumValues) {
			errors = append(errors, ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Value must be one of: %v", enumValues),
			})
		}
	}

	// Check minLength for strings
	if minLength, ok := fieldSchema["minLength"].(int); ok {
		if str, ok := value.(string); ok && len(str) < minLength {
			errors = append(errors, ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("String must be at least %d characters long", minLength),
			})
		}
	} else if minLength, ok := fieldSchema["minLength"].(float64); ok {
		// Fallback for float64 minLength
		if str, ok := value.(string); ok && len(str) < int(minLength) {
			errors = append(errors, ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("String must be at least %d characters long", int(minLength)),
			})
		}
	}

	// Check nested object properties
	if expectedType, ok := fieldSchema["type"].(string); ok && expectedType == "object" {
		if objValue, ok := value.(map[string]interface{}); ok {
			if properties, ok := fieldSchema["properties"].(map[string]interface{}); ok {
				for propName, propSchema := range properties {
					if propValue, exists := objValue[propName]; exists {
						if propErrs := sv.validateField(fmt.Sprintf("%s.%s", fieldName, propName), propValue, propSchema.(map[string]interface{})); len(propErrs) > 0 {
							errors = append(errors, propErrs...)
						}
					}
				}
			}
		}
	}

	return errors
}

// validateType checks if a value matches the expected type
func (sv *SchemaValidator) validateType(value interface{}, expectedType string) bool {
	switch expectedType {
	case "string":
		_, ok := value.(string)
		return ok
	case "integer":
		switch value.(type) {
		case int, int32, int64, float64:
			// JSON numbers are unmarshaled as float64
			if num, ok := value.(float64); ok {
				return num == float64(int(num))
			}
			return true
		default:
			return false
		}
	case "number":
		_, ok := value.(float64)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "array":
		_, ok := value.([]interface{})
		return ok
	case "object":
		_, ok := value.(map[string]interface{})
		return ok
	default:
		return false
	}
}

// validateEnum checks if a value is in the allowed enum values
func (sv *SchemaValidator) validateEnum(value interface{}, enumValues []interface{}) bool {
	for _, enumValue := range enumValues {
		if reflect.DeepEqual(value, enumValue) {
			return true
		}
	}
	return false
}

// GetSupportedTypes returns a list of all supported message types
func (sv *SchemaValidator) GetSupportedTypes() []string {
	types := make([]string, 0, len(sv.schemas))
	for msgType := range sv.schemas {
		types = append(types, msgType)
	}
	return types
}

// CreateErrorResponse creates a standardized error response for invalid messages
func (sv *SchemaValidator) CreateErrorResponse(result ValidationResult) []byte {
	if result.Valid {
		return nil
	}

	errorResponse := map[string]interface{}{
		"type":   "error",
		"valid":  false,
		"errors": result.Errors,
	}

	response, _ := json.Marshal(errorResponse)
	return response
}
