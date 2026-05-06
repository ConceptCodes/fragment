package handlers

import (
	"strings"
	"testing"
	"unicode"
)

func FuzzSessionIDValidation(f *testing.F) {
	f.Add("abc-123")
	f.Add("session-12345")
	f.Add("")
	f.Add("test")
	f.Add("123")
	f.Add("session-with-multiple-dashes")
	f.Add("SESSION_UPPERCASE")
	f.Add(strings.Repeat("a", 1000))

	f.Fuzz(func(t *testing.T, sessionID string) {
		isValid := isValidSessionID(sessionID)

		if sessionID == "" && isValid {
			t.Errorf("empty session ID should not be valid")
		}

		if isValid {
			if len(sessionID) > 255 {
				t.Errorf("valid session ID should not exceed 255 characters, got %d", len(sessionID))
			}

			for _, r := range sessionID {
				if !isAllowedSessionIDChar(r) {
					t.Errorf("session ID %q contains invalid character %q", sessionID, r)
				}
			}

			if strings.HasPrefix(sessionID, "-") || strings.HasSuffix(sessionID, "-") {
				t.Errorf("session ID should not start or end with hyphen: %q", sessionID)
			}

			if strings.Contains(sessionID, "--") {
				t.Errorf("session ID should not contain consecutive hyphens: %q", sessionID)
			}
		}

		if strings.ContainsAny(sessionID, " \t\n\r") && isValid {
			t.Errorf("session ID with whitespace should not be valid: %q", sessionID)
		}

		for _, r := range sessionID {
			if unicode.IsControl(r) && isValid {
				t.Errorf("session ID with control character should not be valid: %q", sessionID)
				break
			}
		}
	})
}

func FuzzLanguageValidation(f *testing.F) {
	f.Add("go")
	f.Add("python")
	f.Add("javascript")
	f.Add("typescript")
	f.Add("")
	f.Add("invalid")
	f.Add("GO")
	f.Add("Python")
	f.Add("JAVASCRIPT")
	f.Add("TypeScript")
	f.Add("go ")
	f.Add(" python")
	f.Add("java")
	f.Add("c++")
	f.Add("rust")

	f.Fuzz(func(t *testing.T, language string) {
		validLanguages := map[string]bool{
			"go":         true,
			"typescript": true,
			"javascript": true,
			"python":     true,
		}

		isValid := validLanguages[strings.ToLower(language)]

		if language == "" && isValid {
			t.Errorf("empty language should not be valid")
		}

		if strings.ContainsAny(language, " \t\n\r") && isValid {
			t.Errorf("language with whitespace should not be valid: %q", language)
		}
	})
}

func isValidSessionID(id string) bool {
	if id == "" {
		return false
	}

	if len(id) > 255 {
		return false
	}

	if strings.HasPrefix(id, "-") || strings.HasSuffix(id, "-") {
		return false
	}

	if strings.Contains(id, "--") {
		return false
	}

	for _, r := range id {
		if !isAllowedSessionIDChar(r) {
			return false
		}
	}

	return true
}

func isAllowedSessionIDChar(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '-'
}
