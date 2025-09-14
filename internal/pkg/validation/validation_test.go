package validation

import (
	"testing"
)

func TestIsValidPhone(t *testing.T) {
	tests := []struct {
		name     string
		phone    string
		expected bool
	}{
		// Valid phone numbers
		{
			name:     "valid phone with digits only",
			phone:    "1234567890",
			expected: true,
		},
		{
			name:     "valid phone with plus sign",
			phone:    "+1234567890",
			expected: true,
		},
		{
			name:     "valid phone with dashes",
			phone:    "123-456-7890",
			expected: true,
		},
		{
			name:     "valid phone with plus and dashes",
			phone:    "+1-234-567-8900",
			expected: true,
		},
		{
			name:     "valid phone with multiple dashes",
			phone:    "123-456-789-0123",
			expected: true,
		},
		{
			name:     "valid phone with plus at beginning",
			phone:    "+123456789012345",
			expected: true,
		},
		{
			name:     "valid phone with only plus",
			phone:    "+",
			expected: true,
		},
		{
			name:     "valid phone with only dash",
			phone:    "-",
			expected: true,
		},
		{
			name:     "valid phone with mixed format",
			phone:    "+1-800-555-0199",
			expected: true,
		},
		{
			name:     "valid phone with multiple plus signs",
			phone:    "++1234567890",
			expected: true,
		},
		{
			name:     "valid phone with multiple dashes",
			phone:    "123--456--7890",
			expected: true,
		},
		{
			name:     "valid phone with plus and dash at end",
			phone:    "1234567890+-",
			expected: true,
		},
		{
			name:     "valid phone with single digit",
			phone:    "1",
			expected: true,
		},
		{
			name:     "valid phone with zero",
			phone:    "0",
			expected: true,
		},
		{
			name:     "valid phone with all zeros",
			phone:    "0000000000",
			expected: true,
		},
		{
			name:     "valid phone with long number",
			phone:    "12345678901234567890",
			expected: true,
		},

		// Invalid phone numbers
		{
			name:     "invalid phone with letters",
			phone:    "123-abc-7890",
			expected: false,
		},
		{
			name:     "invalid phone with spaces",
			phone:    "123 456 7890",
			expected: false,
		},
		{
			name:     "invalid phone with parentheses",
			phone:    "(123) 456-7890",
			expected: false,
		},
		{
			name:     "invalid phone with dots",
			phone:    "123.456.7890",
			expected: false,
		},
		{
			name:     "invalid phone with special characters",
			phone:    "123@456#7890",
			expected: false,
		},
		{
			name:     "invalid phone with asterisk",
			phone:    "123*456*7890",
			expected: false,
		},
		{
			name:     "invalid phone with hash",
			phone:    "123#456#7890",
			expected: false,
		},
		{
			name:     "invalid phone with exclamation mark",
			phone:    "123!456!7890",
			expected: false,
		},
		{
			name:     "invalid phone with question mark",
			phone:    "123?456?7890",
			expected: false,
		},
		{
			name:     "invalid phone with underscore",
			phone:    "123_456_7890",
			expected: false,
		},
		{
			name:     "invalid phone with ampersand",
			phone:    "123&456&7890",
			expected: false,
		},
		{
			name:     "invalid phone with percent",
			phone:    "123%456%7890",
			expected: false,
		},
		{
			name:     "invalid phone with dollar sign",
			phone:    "123$456$7890",
			expected: false,
		},
		{
			name:     "invalid phone with at sign",
			phone:    "123@456@7890",
			expected: false,
		},
		{
			name:     "invalid phone with backslash",
			phone:    "123\\456\\7890",
			expected: false,
		},
		{
			name:     "invalid phone with forward slash",
			phone:    "123/456/7890",
			expected: false,
		},
		{
			name:     "invalid phone with pipe",
			phone:    "123|456|7890",
			expected: false,
		},
		{
			name:     "invalid phone with tilde",
			phone:    "123~456~7890",
			expected: false,
		},
		{
			name:     "invalid phone with backtick",
			phone:    "123`456`7890",
			expected: false,
		},
		{
			name:     "invalid phone with semicolon",
			phone:    "123;456;7890",
			expected: false,
		},
		{
			name:     "invalid phone with colon",
			phone:    "123:456:7890",
			expected: false,
		},
		{
			name:     "invalid phone with comma",
			phone:    "123,456,7890",
			expected: false,
		},
		{
			name:     "invalid phone with period",
			phone:    "123.456.7890",
			expected: false,
		},
		{
			name:     "invalid phone with quotes",
			phone:    "\"1234567890\"",
			expected: false,
		},
		{
			name:     "invalid phone with single quotes",
			phone:    "'1234567890'",
			expected: false,
		},
		{
			name:     "invalid phone with brackets",
			phone:    "[1234567890]",
			expected: false,
		},
		{
			name:     "invalid phone with braces",
			phone:    "{1234567890}",
			expected: false,
		},
		{
			name:     "invalid phone with angle brackets",
			phone:    "<1234567890>",
			expected: false,
		},
		{
			name:     "invalid phone with equals sign",
			phone:    "123=456=7890",
			expected: false,
		},
		{
			name:     "invalid phone with greater than",
			phone:    "123>456>7890",
			expected: false,
		},
		{
			name:     "invalid phone with less than",
			phone:    "123<456<7890",
			expected: false,
		},
		{
			name:     "invalid phone with caret",
			phone:    "123^456^7890",
			expected: false,
		},
		{
			name:     "invalid phone with tab",
			phone:    "123\t456\t7890",
			expected: false,
		},
		{
			name:     "invalid phone with newline",
			phone:    "123\n456\n7890",
			expected: false,
		},
		{
			name:     "invalid phone with carriage return",
			phone:    "123\r456\r7890",
			expected: false,
		},
		{
			name:     "invalid phone with form feed",
			phone:    "123\f456\f7890",
			expected: false,
		},
		{
			name:     "invalid phone with vertical tab",
			phone:    "123\v456\v7890",
			expected: false,
		},

		// Edge cases
		{
			name:     "empty string",
			phone:    "",
			expected: false,
		},
		{
			name:     "string with only spaces",
			phone:    "   ",
			expected: false,
		},
		{
			name:     "string with only tabs",
			phone:    "\t\t\t",
			expected: false,
		},
		{
			name:     "string with only newlines",
			phone:    "\n\n\n",
			expected: false,
		},
		{
			name:     "string with mixed whitespace",
			phone:    " \t\n\r ",
			expected: false,
		},
		{
			name:     "string with unicode characters",
			phone:    "123α456β7890",
			expected: false,
		},
		{
			name:     "string with emoji",
			phone:    "123📞4567890",
			expected: false,
		},
		{
			name:     "string with chinese characters",
			phone:    "123电话4567890",
			expected: false,
		},
		{
			name:     "string with arabic numerals",
			phone:    "123٤٥٦7890",
			expected: false,
		},
		{
			name:     "string with mixed valid and invalid characters",
			phone:    "123-456-7890abc",
			expected: false,
		},
		{
			name:     "string starting with invalid character",
			phone:    "a1234567890",
			expected: false,
		},
		{
			name:     "string ending with invalid character",
			phone:    "1234567890a",
			expected: false,
		},
		{
			name:     "string with invalid character in middle",
			phone:    "123a4567890",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidPhone(tt.phone)
			if result != tt.expected {
				t.Errorf("IsValidPhone(%q) = %v, expected %v", tt.phone, result, tt.expected)
			}
		})
	}
}

func TestIsValidPhone_RegexPattern(t *testing.T) {
	// Test to verify the regex pattern behavior
	tests := []struct {
		name     string
		phone    string
		expected bool
		reason   string
	}{
		{
			name:     "pattern allows digits",
			phone:    "0123456789",
			expected: true,
			reason:   "regex should allow all digits 0-9",
		},
		{
			name:     "pattern allows plus sign",
			phone:    "+",
			expected: true,
			reason:   "regex should allow plus sign",
		},
		{
			name:     "pattern allows dash",
			phone:    "-",
			expected: true,
			reason:   "regex should allow dash",
		},
		{
			name:     "pattern allows combination",
			phone:    "+1-234-567-8900",
			expected: true,
			reason:   "regex should allow combination of digits, plus, and dash",
		},
		{
			name:     "pattern rejects letters",
			phone:    "abc",
			expected: false,
			reason:   "regex should reject letters",
		},
		{
			name:     "pattern rejects spaces",
			phone:    "123 456",
			expected: false,
			reason:   "regex should reject spaces",
		},
		{
			name:     "pattern rejects special chars",
			phone:    "123.456",
			expected: false,
			reason:   "regex should reject dots",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidPhone(tt.phone)
			if result != tt.expected {
				t.Errorf("IsValidPhone(%q) = %v, expected %v. %s", tt.phone, result, tt.expected, tt.reason)
			}
		})
	}
}

func TestIsValidPhone_BoundaryConditions(t *testing.T) {
	// Test boundary conditions and edge cases
	tests := []struct {
		name     string
		phone    string
		expected bool
	}{
		{
			name:     "single valid character - digit",
			phone:    "5",
			expected: true,
		},
		{
			name:     "single valid character - plus",
			phone:    "+",
			expected: true,
		},
		{
			name:     "single valid character - dash",
			phone:    "-",
			expected: true,
		},
		{
			name:     "single invalid character - letter",
			phone:    "a",
			expected: false,
		},
		{
			name:     "single invalid character - space",
			phone:    " ",
			expected: false,
		},
		{
			name:     "very long valid phone",
			phone:    "1234567890123456789012345678901234567890",
			expected: true,
		},
		{
			name:     "phone with only plus signs",
			phone:    "++++++++++",
			expected: true,
		},
		{
			name:     "phone with only dashes",
			phone:    "----------",
			expected: true,
		},
		{
			name:     "phone with alternating plus and dash",
			phone:    "+-+-+-+-+-",
			expected: true,
		},
		{
			name:     "phone with alternating digit and plus",
			phone:    "1+2+3+4+5",
			expected: true,
		},
		{
			name:     "phone with alternating digit and dash",
			phone:    "1-2-3-4-5",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidPhone(tt.phone)
			if result != tt.expected {
				t.Errorf("IsValidPhone(%q) = %v, expected %v", tt.phone, result, tt.expected)
			}
		})
	}
}

// Benchmark tests to measure performance
func BenchmarkIsValidPhone_Valid(b *testing.B) {
	phone := "+1-234-567-8900"
	for i := 0; i < b.N; i++ {
		IsValidPhone(phone)
	}
}

func BenchmarkIsValidPhone_Invalid(b *testing.B) {
	phone := "123-abc-7890"
	for i := 0; i < b.N; i++ {
		IsValidPhone(phone)
	}
}

func BenchmarkIsValidPhone_Short(b *testing.B) {
	phone := "123"
	for i := 0; i < b.N; i++ {
		IsValidPhone(phone)
	}
}

func BenchmarkIsValidPhone_Long(b *testing.B) {
	phone := "1234567890123456789012345678901234567890"
	for i := 0; i < b.N; i++ {
		IsValidPhone(phone)
	}
}
