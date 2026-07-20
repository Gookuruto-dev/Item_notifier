package amazon

import (
	"strings"
	"testing"
)

func TestExtractASINAndDomain(t *testing.T) {
	tests := []struct {
		url          string
		expectedASIN string
		expectedDom  string
		expectError  bool
	}{
		{
			url:          "https://www.amazon.pl/dp/B0CX24T2K9",
			expectedASIN: "B0CX24T2K9",
			expectedDom:  "pl",
			expectError:  false,
		},
		{
			url:          "https://www.amazon.de/gp/product/B0CNWZ72Y4?ref=abc",
			expectedASIN: "B0CNWZ72Y4",
			expectedDom:  "de",
			expectError:  false,
		},
		{
			url:          "https://amazon.fr/dp/B0CNWZ72Y4/ref=something",
			expectedASIN: "B0CNWZ72Y4",
			expectedDom:  "fr",
			expectError:  false,
		},
		{
			url:          "https://www.google.com",
			expectedASIN: "",
			expectedDom:  "",
			expectError:  true,
		},
	}

	for _, tc := range tests {
		asin, domain, err := ExtractASINAndDomain(tc.url)
		if tc.expectError {
			if err == nil {
				t.Errorf("expected error for URL %s, but got none", tc.url)
			}
		} else {
			if err != nil {
				t.Errorf("did not expect error for URL %s, but got: %v", tc.url, err)
			}
			if asin != tc.expectedASIN {
				t.Errorf("expected ASIN %s for URL %s, but got: %s", tc.expectedASIN, tc.url, asin)
			}
			if domain != tc.expectedDom {
				t.Errorf("expected domain %s for URL %s, but got: %s", tc.expectedDom, tc.url, domain)
			}
		}
	}
}

func TestParseSearchResults(t *testing.T) {
	htmlContent := `
	<html>
		<body>
			<div data-component-type="s-search-result" data-asin="B0CX24T2K9">
				<h2>
					<a class="a-link-normal" href="/dp/B0CX24T2K9">
						<span class="a-size-base-plus a-color-base a-text-normal">Beyblade X Hasbro</span>
					</a>
				</h2>
				<span class="a-price"><span class="a-offscreen">120,00 zł</span></span>
				<img class="s-image" src="https://images.amazon.com/img.jpg" />
			</div>
			<div data-component-type="s-search-result" data-asin="">
				<!-- Invalid ASIN -->
			</div>
		</body>
	</html>`

	products, err := ParseSearchResults(strings.NewReader(htmlContent), "pl")
	if err != nil {
		t.Fatalf("unexpected error parsing search results: %v", err)
	}

	if len(products) != 1 {
		t.Fatalf("expected 1 product, got: %d", len(products))
	}

	p := products[0]
	if p.ASIN != "B0CX24T2K9" {
		t.Errorf("expected ASIN B0CX24T2K9, got %s", p.ASIN)
	}
	if p.Name != "Beyblade X Hasbro" {
		t.Errorf("expected Name 'Beyblade X Hasbro', got '%s'", p.Name)
	}
	if p.Price != "120,00 zł" {
		t.Errorf("expected Price '120,00 zł', got '%s'", p.Price)
	}
	if p.URL != "https://www.amazon.pl/dp/B0CX24T2K9" {
		t.Errorf("expected URL https://www.amazon.pl/dp/B0CX24T2K9, got %s", p.URL)
	}
	if p.ImageURL != "https://images.amazon.com/img.jpg" {
		t.Errorf("expected ImageURL https://images.amazon.com/img.jpg, got %s", p.ImageURL)
	}
	if !p.Available {
		t.Errorf("expected product to be available, since it has a price")
	}
}

func TestParseProductPage(t *testing.T) {
	htmlContent := `
	<html>
		<body>
			<span id="productTitle">Beyblade X Launcher</span>
			<div id="corePrice_feature_div">
				<span class="a-offscreen">99,99 zł</span>
			</div>
			<button id="add-to-cart-button">Add</button>
			<img id="landingImage" src="https://images.amazon.com/landing.jpg" />
		</body>
	</html>`

	p, err := ParseProductPage(strings.NewReader(htmlContent), "B0CNWZ72Y4", "pl")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if p.Name != "Beyblade X Launcher" {
		t.Errorf("expected Name 'Beyblade X Launcher', got '%s'", p.Name)
	}
	if p.Price != "99,99 zł" {
		t.Errorf("expected Price '99,99 zł', got '%s'", p.Price)
	}
	if !p.Available {
		t.Errorf("expected product to be available, because add-to-cart button is present")
	}
	if p.ImageURL != "https://images.amazon.com/landing.jpg" {
		t.Errorf("expected ImageURL https://images.amazon.com/landing.jpg, got '%s'", p.ImageURL)
	}
}
