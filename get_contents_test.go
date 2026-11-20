package main

import(
	"testing"
	"reflect"
	"net/url"
)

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

func TestGetURLsFromHTMLAbsolute(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><a href="https://crawler-test.com"><span>Boot.dev</span></a></body></html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
			t.Errorf("couldn't parse input URL: %v", err)
			return
	}

	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://crawler-test.com"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLRelative(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><a href="/page-one"><span>Boot.dev</span></a></body></html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
			t.Errorf("couldn't parse input URL: %v", err)
			return
	}

	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://crawler-test.com/page-one"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLNestedUrls(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html>
									<body>
										<a href="/page-one"><span>Boot.dev</span></a>
										<main>
											<a href="https://crawler-test.com"><span>Boot.dev</span></a>
										</main>
									</body>
								</html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
			t.Errorf("couldn't parse input URL: %v", err)
			return
	}

	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://crawler-test.com/page-one", "https://crawler-test.com"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLMissing(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html>
									<body>
										<a href="/page-one"><span>Boot.dev</span></a>
										<main>
											<a href="https://crawler-test.com"><span>Boot.dev</span></a>
											<a href=""><span>Boot.dev</span></a>
										</main>
									</body>
								</html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
			t.Errorf("couldn't parse input URL: %v", err)
			return
	}

	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://crawler-test.com/page-one", "https://crawler-test.com"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLRelative(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><img src="/logo.png" alt="Logo"></body></html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
			t.Errorf("couldn't parse input URL: %v", err)
			return
	}

	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://crawler-test.com/logo.png"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLMissing(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><img src="" alt="Logo"></body></html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
			t.Errorf("couldn't parse input URL: %v", err)
			return
	}

	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLNested(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html>
									<body>
										<img src="/logo.png" alt="Logo">
										<img src="" alt="Logo">
										<main>
											<img src="https://crawler-test.com/logo.png" alt="Logo">
										</main>
									</body>
								</html>`


	baseURL, err := url.Parse(inputURL)
	if err != nil {
			t.Errorf("couldn't parse input URL: %v", err)
			return
	}

	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://crawler-test.com/logo.png", "https://crawler-test.com/logo.png"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestExtractPageData(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:             "https://crawler-test.com",
		Heading:         "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutgoingLinks:  []string{"https://crawler-test.com/link1"},
		ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageDataInvalidURL(t *testing.T) {
	inputURL := "://Invalidurl"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageDataNoImages(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:             "https://crawler-test.com",
		Heading:         "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutgoingLinks:  []string{"https://crawler-test.com/link1"},
		ImageURLs:      []string{},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageDataNoLinksAndImages(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:             "https://crawler-test.com",
		Heading:         "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutgoingLinks:  []string{},
		ImageURLs:      []string{},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageDataMissingURL(t *testing.T) {
	inputURL := ""
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}
