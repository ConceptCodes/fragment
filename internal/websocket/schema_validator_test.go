package websocket

import (
	"encoding/json"
	"testing"
)

func TestNewSchemaValidator(t *testing.T) {
	sv := NewSchemaValidator()
	if sv == nil {
		t.Fatal("NewSchemaValidator returned nil")
	}
	if len(sv.schemas) == 0 {
		t.Fatal("No schemas initialized")
	}
}

func TestGetSupportedTypes(t *testing.T) {
	sv := NewSchemaValidator()
	types := sv.GetSupportedTypes()

	expectedTypes := []string{"init", "chat", "code", "execution", "user_count", "leave", "file_tree", "ide_state"}

	if len(types) != len(expectedTypes) {
		t.Fatalf("Expected %d types, got %d", len(expectedTypes), len(types))
	}

	for _, expectedType := range expectedTypes {
		found := false
		for _, actualType := range types {
			if actualType == expectedType {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected type %s not found in supported types", expectedType)
		}
	}
}

func TestValidateChatMessage(t *testing.T) {
	sv := NewSchemaValidator()

	// Valid chat message
	message := Message{
		Type:      "chat",
		SessionID: "session123",
		Username:  "testuser",
		Data:      "Hello world",
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if !result.Valid {
		t.Errorf("Valid chat message was rejected: %v", result.Errors)
	}
}

func TestValidateChatMessageMissingField(t *testing.T) {
	sv := NewSchemaValidator()

	// Chat message missing required username field
	message := Message{
		Type:      "chat",
		SessionID: "session123",
		Data:      "Hello world",
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if result.Valid {
		t.Error("Invalid chat message (missing username) was accepted")
	}

	// Check specific error - should fail due to empty string (minLength violation)
	foundUsernameError := false
	for _, err := range result.Errors {
		if err.Field == "username" && err.Message == "String must be at least 1 characters long" {
			foundUsernameError = true
			break
		}
	}
	if !foundUsernameError {
		t.Errorf("Expected username minLength error, got: %v", result.Errors)
	}
}

func TestValidateCodeMessage(t *testing.T) {
	sv := NewSchemaValidator()

	// Valid code message
	message := Message{
		Type:      "code",
		SessionID: "session123",
		Username:  "testuser",
		Data:      "func main() { println('Hello') }",
		Language:  "go",
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if !result.Valid {
		t.Errorf("Valid code message was rejected: %v", result.Errors)
	}
}

func TestValidateCodeMessageInvalidDataType(t *testing.T) {
	sv := NewSchemaValidator()

	// Code message with invalid data type (should be string)
	message := Message{
		Type:      "code",
		SessionID: "session123",
		Username:  "testuser",
		Data:      123, // Invalid: should be string
		Language:  "go",
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if result.Valid {
		t.Error("Invalid code message (wrong data type) was accepted")
	}

	// Check specific error
	foundDataError := false
	for _, err := range result.Errors {
		if err.Field == "data" {
			foundDataError = true
			break
		}
	}
	if !foundDataError {
		t.Errorf("Expected data field error, got: %v", result.Errors)
	}
}

func TestValidateUnknownMessageType(t *testing.T) {
	sv := NewSchemaValidator()

	// Unknown message type
	message := Message{
		Type:      "unknown_type",
		SessionID: "session123",
		Username:  "testuser",
		Data:      "test",
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if result.Valid {
		t.Error("Unknown message type was accepted")
	}

	// Check specific error
	if len(result.Errors) != 1 {
		t.Fatalf("Expected 1 error, got %d", len(result.Errors))
	}

	err := result.Errors[0]
	if err.Field != "type" {
		t.Errorf("Expected type field error, got field: %s", err.Field)
	}
	if err.Message != "Unknown message type: unknown_type" {
		t.Errorf("Expected unknown type error message, got: %s", err.Message)
	}
}

func TestValidateInitMessage(t *testing.T) {
	sv := NewSchemaValidator()

	// Valid init message
	message := Message{
		Type:      "init",
		SessionID: "session123",
		Username:  "testuser",
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if !result.Valid {
		t.Errorf("Valid init message was rejected: %v", result.Errors)
	}
}

func TestValidateInitMessageMissingSessionID(t *testing.T) {
	sv := NewSchemaValidator()

	// Init message missing required session_id
	message := Message{
		Type:      "init",
		Username:  "testuser",
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if result.Valid {
		t.Error("Invalid init message (missing session_id) was accepted")
	}

	// Check specific error - should fail due to empty string (minLength violation)
	foundSessionError := false
	for _, err := range result.Errors {
		if err.Field == "session_id" && err.Message == "String must be at least 1 characters long" {
			foundSessionError = true
			break
		}
	}
	if !foundSessionError {
		t.Errorf("Expected session_id minLength error, got: %v", result.Errors)
	}
}

func TestValidateFileTreeMessage(t *testing.T) {
	sv := NewSchemaValidator()

	// Valid file_tree message
	data := map[string]interface{}{
		"action":       "create",
		"path":         "/test/file.txt",
		"content":      "Hello world",
		"is_directory": false,
	}

	message := Message{
		Type:      "file_tree",
		SessionID: "session123",
		Username:  "testuser",
		Data:      data,
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if !result.Valid {
		t.Errorf("Valid file_tree message was rejected: %v", result.Errors)
	}
}

func TestValidateFileTreeMessageWithProductionFields(t *testing.T) {
	sv := NewSchemaValidator()

	rawData := `{
		"type": "file_tree",
		"session_id": "session123",
		"username": "testuser",
		"data": {
			"action": "create",
			"path": "project/helpers.ts",
			"name": "helpers.ts",
			"parent_path": "project",
			"is_folder": false,
			"content": "export const value = 1;"
		}
	}`

	result := sv.ValidateRawMessage([]byte(rawData), "file_tree")
	if !result.Valid {
		t.Errorf("Valid production file_tree message was rejected: %v", result.Errors)
	}
}

func TestValidateFileTreeMessageInvalidAction(t *testing.T) {
	sv := NewSchemaValidator()

	// File tree message with invalid action
	data := map[string]interface{}{
		"action":       "invalid_action",
		"path":         "/test/file.txt",
		"content":      "Hello world",
		"is_directory": false,
	}

	message := Message{
		Type:      "file_tree",
		SessionID: "session123",
		Username:  "testuser",
		Data:      data,
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if result.Valid {
		t.Error("Invalid file_tree message (wrong action) was accepted")
	}
}

func TestValidateIdeStateMessage(t *testing.T) {
	sv := NewSchemaValidator()

	// Valid ide_state message with cursor action
	data := map[string]interface{}{
		"action": "cursor",
		"file":   "/test/file.txt",
		"line":   10,
		"column": 5,
	}

	message := Message{
		Type:      "ide_state",
		SessionID: "session123",
		Username:  "testuser",
		Data:      data,
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if !result.Valid {
		t.Errorf("Valid ide_state message was rejected: %v", result.Errors)
	}
}

func TestValidateExecutionMessage(t *testing.T) {
	sv := NewSchemaValidator()

	// Valid execution message
	data := map[string]interface{}{
		"command": "go",
		"args":    []interface{}{"run", "main.go"},
	}

	message := Message{
		Type:      "execution",
		SessionID: "session123",
		Username:  "testuser",
		Data:      data,
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if !result.Valid {
		t.Errorf("Valid execution message was rejected: %v", result.Errors)
	}
}

func TestValidateUserCountMessage(t *testing.T) {
	sv := NewSchemaValidator()

	// Valid user_count message
	message := Message{
		Type:      "user_count",
		SessionID: "session123",
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if !result.Valid {
		t.Errorf("Valid user_count message was rejected: %v", result.Errors)
	}
}

func TestValidateLeaveMessage(t *testing.T) {
	sv := NewSchemaValidator()

	// Valid leave message
	message := Message{
		Type:      "leave",
		SessionID: "session123",
		Username:  "testuser",
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if !result.Valid {
		t.Errorf("Valid leave message was rejected: %v", result.Errors)
	}
}

func TestValidateRawMessage(t *testing.T) {
	sv := NewSchemaValidator()

	// Valid raw chat message
	rawData := `{
		"type": "chat",
		"session_id": "session123",
		"username": "testuser",
		"data": "Hello world",
		"timestamp": 1234567890
	}`

	result := sv.ValidateRawMessage([]byte(rawData), "chat")
	if !result.Valid {
		t.Errorf("Valid raw chat message was rejected: %v", result.Errors)
	}
}

func TestValidateRawMessageInvalidJSON(t *testing.T) {
	sv := NewSchemaValidator()

	// Invalid JSON
	rawData := `{"type": "chat", "session_id": "session123", "username": "testuser", "data": "Hello world", "timestamp": 1234567890`

	result := sv.ValidateRawMessage([]byte(rawData), "chat")
	if result.Valid {
		t.Error("Invalid JSON was accepted")
	}

	// Check specific error
	foundJSONError := false
	for _, err := range result.Errors {
		if err.Field == "json" {
			foundJSONError = true
			break
		}
	}
	if !foundJSONError {
		t.Errorf("Expected JSON field error, got: %v", result.Errors)
	}
}

func TestValidateRawMessageUnknownType(t *testing.T) {
	sv := NewSchemaValidator()

	// Valid JSON but unknown type
	rawData := `{"type": "unknown_type", "session_id": "session123"}`

	result := sv.ValidateRawMessage([]byte(rawData), "unknown_type")
	if result.Valid {
		t.Error("Unknown message type was accepted")
	}

	// Check specific error
	if len(result.Errors) != 1 {
		t.Fatalf("Expected 1 error, got %d", len(result.Errors))
	}

	err := result.Errors[0]
	if err.Field != "type" {
		t.Errorf("Expected type field error, got field: %s", err.Field)
	}
}

func TestValidateChatMessageEmptyUsername(t *testing.T) {
	sv := NewSchemaValidator()

	// Chat message with empty username (violates minLength)
	message := Message{
		Type:      "chat",
		SessionID: "session123",
		Username:  "", // Empty string violates minLength: 1
		Data:      "Hello world",
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if result.Valid {
		t.Error("Chat message with empty username was accepted")
	}

	// Check specific error
	foundUsernameError := false
	for _, err := range result.Errors {
		if err.Field == "username" {
			foundUsernameError = true
			break
		}
	}
	if !foundUsernameError {
		t.Errorf("Expected username field error for empty string, got: %v", result.Errors)
	}
}

func TestValidateChatMessageEmptyData(t *testing.T) {
	sv := NewSchemaValidator()

	// Chat message with empty data (violates minLength)
	message := Message{
		Type:      "chat",
		SessionID: "session123",
		Username:  "testuser",
		Data:      "", // Empty string violates minLength: 1
		Timestamp: 1234567890,
	}

	result := sv.ValidateMessage(message)
	if result.Valid {
		t.Error("Chat message with empty data was accepted")
	}

	// Check specific error
	foundDataError := false
	for _, err := range result.Errors {
		if err.Field == "data" {
			foundDataError = true
			break
		}
	}
	if !foundDataError {
		t.Errorf("Expected data field error for empty string, got: %v", result.Errors)
	}
}

func TestCreateErrorResponse(t *testing.T) {
	sv := NewSchemaValidator()

	// Test with valid result (should return nil)
	validResult := ValidationResult{Valid: true}
	response := sv.CreateErrorResponse(validResult)
	if response != nil {
		t.Error("Expected nil response for valid result")
	}

	// Test with invalid result
	invalidResult := ValidationResult{
		Valid: false,
		Errors: []ValidationError{
			{Field: "username", Message: "Missing required field"},
			{Field: "data", Message: "Expected type string"},
		},
	}

	response = sv.CreateErrorResponse(invalidResult)
	if response == nil {
		t.Fatal("Expected non-nil response for invalid result")
	}

	// Parse response to verify structure
	var errorResponse map[string]interface{}
	if err := json.Unmarshal(response, &errorResponse); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	// Check response fields
	if errorResponse["type"] != "error" {
		t.Errorf("Expected error type, got: %v", errorResponse["type"])
	}
	if errorResponse["valid"] != false {
		t.Errorf("Expected valid=false, got: %v", errorResponse["valid"])
	}
	if errors, ok := errorResponse["errors"].([]interface{}); !ok || len(errors) != 2 {
		t.Errorf("Expected 2 errors in response, got: %v", errorResponse["errors"])
	}
}

func TestValidateType(t *testing.T) {
	sv := NewSchemaValidator()

	// Test string type validation
	if !sv.validateType("hello", "string") {
		t.Error("String validation failed for valid string")
	}
	if sv.validateType(123, "string") {
		t.Error("String validation passed for non-string")
	}

	// Test integer type validation
	if !sv.validateType(42, "integer") {
		t.Error("Integer validation failed for valid integer")
	}
	if !sv.validateType(int64(42), "integer") {
		t.Error("Integer validation failed for int64")
	}
	if !sv.validateType(float64(42), "integer") {
		t.Error("Integer validation failed for float64 representing integer")
	}
	if sv.validateType(float64(42.5), "integer") {
		t.Error("Integer validation passed for float64 with decimal")
	}

	// Test boolean type validation
	if !sv.validateType(true, "boolean") {
		t.Error("Boolean validation failed for valid boolean")
	}
	if sv.validateType("true", "boolean") {
		t.Error("Boolean validation passed for non-boolean")
	}

	// Test array type validation
	if !sv.validateType([]interface{}{1, 2, 3}, "array") {
		t.Error("Array validation failed for valid array")
	}
	if sv.validateType("not an array", "array") {
		t.Error("Array validation passed for non-array")
	}

	// Test object type validation
	if !sv.validateType(map[string]interface{}{"key": "value"}, "object") {
		t.Error("Object validation failed for valid object")
	}
	if sv.validateType("not an object", "object") {
		t.Error("Object validation passed for non-object")
	}
}

func TestValidateEnum(t *testing.T) {
	sv := NewSchemaValidator()

	enumValues := []interface{}{"red", "green", "blue"}

	// Test valid enum values
	if !sv.validateEnum("red", enumValues) {
		t.Error("Enum validation failed for valid value")
	}
	if !sv.validateEnum("green", enumValues) {
		t.Error("Enum validation failed for valid value")
	}

	// Test invalid enum value
	if sv.validateEnum("yellow", enumValues) {
		t.Error("Enum validation passed for invalid value")
	}

	// Test with different types
	if !sv.validateEnum(42, []interface{}{42, "hello"}) {
		t.Error("Enum validation failed for valid integer value")
	}
	if sv.validateEnum(43, []interface{}{42, "hello"}) {
		t.Error("Enum validation passed for invalid integer value")
	}
}

func TestValidateAdditionalProperties(t *testing.T) {
	sv := NewSchemaValidator()

	// Test message with additional properties (should be rejected)
	message := Message{
		Type:      "chat",
		SessionID: "session123",
		Username:  "testuser",
		Data:      "Hello world",
		Timestamp: 1234567890,
	}

	// Convert to map and add additional property
	messageMap := sv.messageToMap(message)
	messageMap["extra_field"] = "should not be allowed"

	schema := sv.schemas["chat"]
	result := sv.validateAgainstSchema(messageMap, schema)

	if result.Valid {
		t.Error("Message with additional properties was accepted")
	}

	// Check for additional properties error
	foundAdditionalError := false
	for _, err := range result.Errors {
		if err.Field == "extra_field" && err.Message == "Additional property not allowed" {
			foundAdditionalError = true
			break
		}
	}
	if !foundAdditionalError {
		t.Errorf("Expected additional properties error, got: %v", result.Errors)
	}
}
