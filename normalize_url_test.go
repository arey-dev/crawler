package main

import(
	"testing"
	"strings"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct{
		name        string
		inputURL    string
		expected    string
		expectedErr string
	}{
		{
			name: "remove scheme",
			inputURL: "https://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name: "remove scheme - http",
			inputURL: "http://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name: "remove trailing slash",
			inputURL: "http://www.boot.dev/blog/path///",
			expected: "www.boot.dev/blog/path",
		},
		{
			name: "lower case capitals",
			inputURL: "https://BOOT.dev/BLOG/path",
			expected: "boot.dev/blog/path",
		},
		{
			name: "invalid url",
			inputURL: "://ffp",
			expected: "",
			expectedErr: "Couldn't parse URL",
		},
		{
			name: "invalid url - missing hostname",
			inputURL: "https://",
			expected: "",
			expectedErr: "Couldn't parse URL",
		},
		{
			name: "invalid url - missing scheme",
			inputURL: "example.com",
			expected: "",
			expectedErr: "Couldn't parse URL",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)
			if err != nil && !strings.Contains(err.Error(), tc.expectedErr) {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			} else if err != nil && tc.expectedErr == "" {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			} else if err == nil && tc.expectedErr != "" {
				t.Errorf("Test %v - '%s' FAIL: expected error: '%v' but got none", i, tc.name, tc.expectedErr)
				return
			}

			if actual != tc.expected {
				t.Errorf("Test %v - '%s' FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
