package exception

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
)

func TestReportException(t *testing.T) {
	// Capture log output
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer func() {
		log.SetOutput(os.Stderr)
	}()

	tests := []struct {
		name     string
		input    any
		expected string
	}{
		{
			name:     "string error",
			input:    "test error message",
			expected: "test error message",
		},
		{
			name:     "error interface",
			input:    &testError{msg: "custom error"},
			expected: "custom error",
		},
		{
			name:     "nil input",
			input:    nil,
			expected: "<nil>",
		},
		{
			name:     "integer input",
			input:    42,
			expected: "42",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			
			ReportException(tt.input)
			
			output := buf.String()
			if !strings.Contains(output, tt.expected) {
				t.Errorf("ReportException() output = %v, expected to contain %v", output, tt.expected)
			}
			
			// Verify that the output contains stack trace information
			if !strings.Contains(output, "ReportException") {
				t.Errorf("ReportException() should contain stack trace information")
			}
		})
	}
}

// testError is a custom error type for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
