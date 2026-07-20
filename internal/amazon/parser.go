package amazon

import (
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Product struct {
	ASIN      string `json:"asin"`
	Domain    string `json:"domain"`
	Name      string `json:"name"`
	Price     string `json:"price"`
	Available bool   `json:"available"`
	URL       string `json:"url"`
	ImageURL  string `json:"image_url"`
}

var (
	asinRegex   = regexp.MustCompile(`/(?:dp|gp/product)/([A-Z0-9]{10})`)
	domainRegex = regexp.MustCompile(`amazon\.(pl|de|fr)`)
)

// ExtractASINAndDomain parses an Amazon URL to extract the ASIN and domain suffix.
func ExtractASINAndDomain(rawURL string) (string, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", fmt.Errorf("failed to parse URL: %w", err)
	}

	// Try host first
	domainMatches := domainRegex.FindStringSubmatch(u.Host)
	domain := ""
	if len(domainMatches) >= 2 {
		domain = domainMatches[1]
	}

	// Fallback to path checking if domain matches are empty
	if domain == "" {
		domainMatches = domainRegex.FindStringSubmatch(rawURL)
		if len(domainMatches) >= 2 {
			domain = domainMatches[1]
		}
	}

	if domain == "" {
		return "", "", fmt.Errorf("could not extract domain (pl, de, fr) from URL: %s", rawURL)
	}

	asinMatches := asinRegex.FindStringSubmatch(u.Path)
	if len(asinMatches) < 2 {
		// Try find anywhere in URL
		asinMatches = asinRegex.FindStringSubmatch(rawURL)
		if len(asinMatches) < 2 {
			return "", "", fmt.Errorf("could not extract ASIN from URL: %s", rawURL)
		}
	}
	asin := asinMatches[1]

	return asin, domain, nil
}

// ParseSearchResults parses an Amazon search result page.
func ParseSearchResults(reader io.Reader, domain string) ([]Product, error) {
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to load HTML: %w", err)
	}

	var products []Product
	baseURL := GetDomainURL(domain)

	doc.Find("div[data-component-type='s-search-result']").Each(func(i int, s *goquery.Selection) {
		asin, exists := s.Attr("data-asin")
		if !exists || asin == "" {
			return
		}

		// Title
		titleSel := s.Find("h2 a span").First()
		if titleSel.Length() == 0 {
			titleSel = s.Find(".a-size-base-plus.a-color-base.a-text-normal").First()
		}
		title := strings.TrimSpace(titleSel.Text())

		// Price
		priceSel := s.Find(".a-price .a-offscreen").First()
		price := strings.TrimSpace(priceSel.Text())

		// URL
		linkSel := s.Find("h2 a.a-link-normal").First()
		href, _ := linkSel.Attr("href")
		var productURL string
		if href != "" {
			if strings.HasPrefix(href, "http") {
				productURL = href
			} else {
				productURL = baseURL + href
			}
		} else {
			productURL = fmt.Sprintf("%s/dp/%s", baseURL, asin)
		}

		// Image
		imgSel := s.Find("img.s-image").First()
		imgURL, _ := imgSel.Attr("src")

		products = append(products, Product{
			ASIN:      asin,
			Domain:    domain,
			Name:      title,
			Price:     price,
			Available: price != "", // In search results, if it has a price, it is generally available
			URL:       productURL,
			ImageURL:  imgURL,
		})
	})

	return products, nil
}

// ParseProductPage parses an Amazon product details page.
func ParseProductPage(reader io.Reader, asin, domain string) (*Product, error) {
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to load HTML: %w", err)
	}

	// Title
	name := strings.TrimSpace(doc.Find("#productTitle").First().Text())
	if name == "" {
		name = strings.TrimSpace(doc.Find("meta[name='title']").AttrOr("content", ""))
	}

	// Price
	price := ""
	priceSel := doc.Find("#price_inside_buybox").First()
	if priceSel.Length() == 0 {
		priceSel = doc.Find("#corePrice_feature_div .a-offscreen").First()
	}
	if priceSel.Length() == 0 {
		priceSel = doc.Find(".a-price .a-offscreen").First()
	}
	price = strings.TrimSpace(priceSel.Text())

	// Availability check
	available := false
	
	// Check if there is an Add to Cart or Buy Now button
	addToCart := doc.Find("#add-to-cart-button").Length() > 0
	buyNow := doc.Find("#buy-now-button").Length() > 0
	if addToCart || buyNow {
		available = true
	} else {
		// Check availability text
		availText := strings.ToLower(doc.Find("#availability").Text() + " " + doc.Find("#outOfStock").Text())
		
		// Determine if explicitly unavailable
		if strings.Contains(availText, "niedostępny") || 
		   strings.Contains(availText, "nicht verfügbar") || 
		   strings.Contains(availText, "unavailable") || 
		   strings.Contains(availText, "indisponible") ||
		   strings.Contains(availText, "currently out of stock") {
			available = false
		} else if price != "" {
			available = true
		}
	}

	// Image URL
	imgSel := doc.Find("#landingImage").First()
	imgURL, _ := imgSel.Attr("src")
	if imgURL == "" {
		imgURL, _ = doc.Find("#imgBlkFront").Attr("src")
	}

	baseURL := GetDomainURL(domain)
	productURL := fmt.Sprintf("%s/dp/%s", baseURL, asin)

	return &Product{
		ASIN:      asin,
		Domain:    domain,
		Name:      name,
		Price:     price,
		Available: available,
		URL:       productURL,
		ImageURL:  imgURL,
	}, nil
}
