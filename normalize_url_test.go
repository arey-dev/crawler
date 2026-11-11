package main

import(
	"testing"
	"strings"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct{
		name          string
		inputURL      string
		expected      string
	  errorContains string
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
			errorContains: "couldn't parse URL",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)
			if err != nil && !strings.Contains(err.Error(), tc.errorContains) {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			} else if err != nil && tc.errorContains == "" {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			} else if err == nil && tc.errorContains != "" {
				t.Errorf("Test %v - '%s' FAIL: expected error: '%v' but got none", i, tc.name, tc.errorContains)
				return
			}

			if actual != tc.expected {
				t.Errorf("Test %v - '%s' FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}


func TestGetHeadingFromHTML(t *testing.T) {
	tests := []struct{
		name      string
		inputBody string
		expected  string
	}{
		{
			name: "basic",
			inputBody: "<html><body><h1>Test Title</h1></body></html>",
			expected: "Test Title",
		},
		{
			name: "h2 fallback",
			inputBody: "<html><body><h2>h2 fallback</h2></body></html>",
			expected: "h2 fallback",
		},
		{
			name: "no content h1 with h2 fallback",
			inputBody: "<html><body><h1></h1><h2>h2 fallback</h2></body></html>",
			expected: "h2 fallback",
		},
		{
			name: "missing h1 and h2",
			inputBody: "<html><body></body></html>",
			expected: "",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getHeadingFromHTML(tc.inputBody)
			expected := tc.expected

			if actual != expected {
				t.Errorf("Test %v - %s FAIL: expected %q, got %q", i, tc.name, expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct{
		name			string
		inputBody string
		expected	string
	}{
		{
			name: "Main priority",
			inputBody: `<html><body>
										<p>Outside paragraph.</p>
										<main>
											<p>Main paragraph.</p>
										</main>
									</body></html>`,
			expected: "Main paragraph.",
		},
		{
			name: "paragraph without main tag",
			inputBody: `<html><body>
										<p>Outside paragraph.</p>
									</body></html>`,
			expected: "Outside paragraph.",
		},
		{
			name: "first paragraph",
			inputBody: `<html><body>
										<p>Outside paragraph.</p>
										<main>
											<p>Main paragraph.</p>
											<p>second paragraph</p>
										</main>
									</body></html>`,
			expected: "Main paragraph.",
		},
		{
			name: "first paragraph wihtout main",
			inputBody: `<html><body>
										<p>Outside paragraph.</p>
										<p>second paragraph</p>
									</body></html>`,
			expected: "Outside paragraph.",
		},
		{
			name: "no paragraph",
			inputBody: `<html><body>
										<main><h1>bruh</h1></main>
									</body></html>`,
			expected: "",
		},
	}


	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
		  actual := getFirstParagraphFromHTML(tc.inputBody)
			expected := tc.expected

			if actual != expected {
				t.Errorf("Test %v - %s FAIL: expected %q, got %q", i, tc.name, expected, actual)
			}
		})
	}

}
