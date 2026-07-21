package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"amazon_sniper/internal/amazon"
)

type DiscordEmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

type DiscordEmbedImage struct {
	URL string `json:"url"`
}

type DiscordEmbed struct {
	Title       string               `json:"title"`
	Description string               `json:"description,omitempty"`
	URL         string               `json:"url,omitempty"`
	Color       int                  `json:"color,omitempty"`
	Fields      []DiscordEmbedField  `json:"fields,omitempty"`
	Thumbnail   *DiscordEmbedImage   `json:"thumbnail,omitempty"`
	Timestamp   string               `json:"timestamp,omitempty"`
}

type DiscordWebhookPayload struct {
	Content string         `json:"content,omitempty"`
	Embeds  []DiscordEmbed `json:"embeds,omitempty"`
}

type Notifier struct {
	webhookURL  string
	userMention string
}

func NewNotifier(webhookURL, userMention string) *Notifier {
	return &Notifier{
		webhookURL:  webhookURL,
		userMention: userMention,
	}
}

// SendNewProductNotification sends a Discord rich embed notification for a new search result.
func (n *Notifier) SendNewProductNotification(p amazon.Product) error {
	if n.webhookURL == "" || n.webhookURL == "YOUR_DISCORD_WEBHOOK_URL_HERE" {
		return nil
	}

	embed := DiscordEmbed{
		Title:       "🚀 Wykryto Nowość Hasbro Beyblade!",
		Description: p.Name,
		URL:         p.URL,
		Color:       3447003, // Blue (0x3498db)
		Fields: []DiscordEmbedField{
			{Name: "Domena", Value: fmt.Sprintf("amazon.%s", p.Domain), Inline: true},
			{Name: "ASIN", Value: p.ASIN, Inline: true},
			{Name: "Cena", Value: getPriceValue(p.Price), Inline: true},
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	if p.ImageURL != "" {
		embed.Thumbnail = &DiscordEmbedImage{URL: p.ImageURL}
	}

	payload := DiscordWebhookPayload{
		Content: n.userMention,
		Embeds:  []DiscordEmbed{embed},
	}

	return n.sendPayload(payload)
}

// SendAvailabilityNotification sends a Discord notification when a monitored product's availability changes.
func (n *Notifier) SendAvailabilityNotification(p amazon.Product) error {
	if n.webhookURL == "" || n.webhookURL == "YOUR_DISCORD_WEBHOOK_URL_HERE" {
		return nil
	}

	var title string
	var color int

	if p.Available {
		title = "🟢 Produkt z listy stał się DOSTĘPNY!"
		color = 3066993 // Green (0x2ecc71)
	} else {
		title = "🔴 Produkt z listy stał się NIEDOSTĘPNY!"
		color = 15158332 // Red (0xe74c3c)
	}

	embed := DiscordEmbed{
		Title:       title,
		Description: p.Name,
		URL:         p.URL,
		Color:       color,
		Fields: []DiscordEmbedField{
			{Name: "Domena", Value: fmt.Sprintf("amazon.%s", p.Domain), Inline: true},
			{Name: "ASIN", Value: p.ASIN, Inline: true},
			{Name: "Cena", Value: getPriceValue(p.Price), Inline: true},
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	if p.ImageURL != "" {
		embed.Thumbnail = &DiscordEmbedImage{URL: p.ImageURL}
	}

	payload := DiscordWebhookPayload{
		Content: n.userMention,
		Embeds:  []DiscordEmbed{embed},
	}

	return n.sendPayload(payload)
}

func getPriceValue(price string) string {
	if price == "" {
		return "Nieznana"
	}
	return price
}

func (n *Notifier) sendPayload(payload DiscordWebhookPayload) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal discord payload: %w", err)
	}

	resp, err := http.Post(n.webhookURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to send post to discord webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("discord API returned bad status code: %d", resp.StatusCode)
	}

	return nil
}
