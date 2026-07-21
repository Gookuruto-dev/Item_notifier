package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"amazon_sniper/internal/amazon"
	"amazon_sniper/internal/config"
	"amazon_sniper/internal/notifier"
	"amazon_sniper/internal/storage"
)

func main() {
	log.Println("=== Amazon Sniper Bot (Wersja Wielowątkowa) uruchamia się ===")

	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("Błąd podczas pobierania katalogu roboczego: %v", err)
	}

	configPath := filepath.Join(cwd, "config.json")
	statePath := filepath.Join(cwd, "state.json")

	log.Printf("Plik konfiguracyjny: %s", configPath)
	log.Printf("Plik stanu: %s", statePath)

	cfgManager := config.NewManager(configPath)
	_, err = cfgManager.Load()
	if err != nil {
		log.Fatalf("Błąd ładowania konfiguracji: %v", err)
	}

	store := storage.NewStore(statePath)
	if err := store.Load(); err != nil {
		log.Fatalf("Błąd ładowania bazy stanu: %v", err)
	}

	client := amazon.NewClient()
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Uruchomienie pętli w osobnych goroutines
	go runSearchLoop(cfgManager, store, client, rng)
	go runMonitorLoop(cfgManager, store, client, rng)

	// Blokujemy główny wątek, aby program nie zakończył działania
	select {}
}

func runSearchLoop(cfgManager *config.Manager, store *storage.Store, client *amazon.Client, rng *rand.Rand) {
	log.Println("[INFO] Wątek wyszukiwania nowości został uruchomiony.")
	for {
		cfg, err := cfgManager.Load()
		if err != nil {
			log.Printf("[BŁĄD WYSZUKIWANIA] Nie udało się przeładować konfiguracji: %v. Używam poprzedniej cache.", err)
			cfg = cfgManager.Get()
		}

		if cfg.EnableSearch == nil || !*cfg.EnableSearch {
			log.Println("[INFO] Wyszukiwanie nowości wyłączone w konfiguracji. Pomijam cykl.")
			time.Sleep(time.Duration(cfg.SearchIntervalMinutes) * time.Minute)
			continue
		}

		discNotifier := notifier.NewNotifier(cfg.DiscordWebhookURL, cfg.DiscordUserMention)
		log.Println("[URUCHOMIENIE CYKLU WYSZUKIWANIA] Sprawdzanie nowości na Amazon...")

		for _, domain := range cfg.Domains {
			for _, query := range cfg.SearchQueries {
				log.Printf("[WYSZUKIWANIE] Szukam '%s' na amazon.%s...", query, domain)

				searchURL := fmt.Sprintf("%s/s?k=%s&s=date-desc-rank", amazon.GetDomainURL(domain), url.QueryEscape(query))
				resp, err := client.Get(searchURL)
				if err != nil {
					log.Printf("[BŁĄD WYSZUKIWANIA] Nie udało się połączyć z amazon.%s: %v", domain, err)
					continue
				}

				if resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusTooManyRequests {
					log.Printf("[OSTRZEŻENIE] Amazon.%s zablokował zapytanie wyszukiwania (Status: %d). Pomijam.", domain, resp.StatusCode)
					resp.Body.Close()
					continue
				}

				products, err := amazon.ParseSearchResults(resp.Body, domain)
				resp.Body.Close()

				if err != nil {
					log.Printf("[BŁĄD PARSOWANIA] Błąd podczas parsowania wyników wyszukiwania amazon.%s: %v", domain, err)
					continue
				}

				log.Printf("[INFO] Znaleziono %d produktów na amazon.%s dla zapytania '%s'", len(products), domain, query)

				newProductsCount := 0
				for _, p := range products {
					if !store.IsSeen(p.ASIN, p.Domain) {
						newProductsCount++
						log.Printf("[NOWOŚĆ] Znaleziono nowy produkt! ASIN: %s, Nazwa: %s, Cena: %s", p.ASIN, p.Name, p.Price)
						
						// Atomowy zapis stanu, by uniknąć problemów współbieżności
						if err := store.MarkSeenAndSave(p.ASIN, p.Domain); err != nil {
							log.Printf("[BŁĄD ZAPISU] Błąd zapisu stanu: %v", err)
						}

						if err := discNotifier.SendNewProductNotification(p); err != nil {
							log.Printf("[BŁĄD NOTYFIKACJI] Błąd wysyłania na Discord: %v", err)
						}
					}
				}

				if newProductsCount > 0 {
					log.Printf("[WYSZUKIWANIE] Wykryto i zgłoszono %d nowych produktów.", newProductsCount)
				}

				// Opóźnienie jitter między zapytaniami do różnych domen/fraz
				jitter := time.Duration(rng.Intn(3000)+2000) * time.Millisecond
				time.Sleep(jitter)
			}
		}

		log.Printf("[KONIEC CYKLU WYSZUKIWANIA] Następne wyszukiwanie za %d minut(y).", cfg.SearchIntervalMinutes)
		time.Sleep(time.Duration(cfg.SearchIntervalMinutes) * time.Minute)
	}
}

func runMonitorLoop(cfgManager *config.Manager, store *storage.Store, client *amazon.Client, rng *rand.Rand) {
	log.Println("[INFO] Wątek monitorowania listy zakupów został uruchomiony.")
	for {
		cfg, err := cfgManager.Load()
		if err != nil {
			log.Printf("[BŁĄD MONITOROWANIA] Nie udało się przeładować konfiguracji: %v. Używam poprzedniej cache.", err)
			cfg = cfgManager.Get()
		}

		if cfg.EnableMonitor == nil || !*cfg.EnableMonitor {
			log.Println("[INFO] Monitorowanie listy wyłączone w konfiguracji. Pomijam cykl.")
			time.Sleep(time.Duration(cfg.MonitorIntervalMinutes) * time.Minute)
			continue
		}

		discNotifier := notifier.NewNotifier(cfg.DiscordWebhookURL, cfg.DiscordUserMention)
		
		if len(cfg.MonitoredURLs) > 0 {
			log.Println("[URUCHOMIENIE CYKLU MONITORINGU] Sprawdzanie dostępności produktów z listy...")
			for _, productURL := range cfg.MonitoredURLs {
				asin, domain, err := amazon.ExtractASINAndDomain(productURL)
				if err != nil {
					log.Printf("[BŁĄD URL] Niepoprawny adres URL produktu w configu: %s (Błąd: %v)", productURL, err)
					continue
				}

				log.Printf("[PRODUKT] Sprawdzam ASIN: %s na amazon.%s...", asin, domain)

				productPageURL := fmt.Sprintf("%s/dp/%s", amazon.GetDomainURL(domain), asin)
				resp, err := client.Get(productPageURL)
				if err != nil {
					log.Printf("[BŁĄD PROFILU] Błąd pobierania produktu %s na amazon.%s: %v", asin, domain, err)
					continue
				}

				if resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusTooManyRequests {
					log.Printf("[OSTRZEŻENIE] Amazon.%s zablokował zapytanie o produkt %s (Status: %d). Pomijam.", domain, asin, resp.StatusCode)
					resp.Body.Close()
					continue
				}

				product, err := amazon.ParseProductPage(resp.Body, asin, domain)
				resp.Body.Close()

				if err != nil {
					log.Printf("[BŁĄD PARSERA] Błąd podczas parsowania produktu %s na amazon.%s: %v", asin, domain, err)
					continue
				}

				lastAvail, tracked := store.GetAvailability(asin, domain)
				if !tracked {
					log.Printf("[MONITORING] Pierwsze śledzenie produktu %s. Status: %t, Cena: %s", asin, product.Available, product.Price)
					
					// Atomowy zapis stanu
					if err := store.SetAvailabilityAndSave(asin, domain, product.Available); err != nil {
						log.Printf("[BŁĄD ZAPISU] %v", err)
					}

					if product.Available {
						if err := discNotifier.SendAvailabilityNotification(*product); err != nil {
							log.Printf("[BŁĄD NOTYFIKACJI] %v", err)
						}
					}
				} else if lastAvail != product.Available {
					log.Printf("[ZMIANA STANU] Status produktu %s uległ zmianie! Dostępny: %t (Poprzednio: %t), Cena: %s", 
						asin, product.Available, lastAvail, product.Price)
					
					// Atomowy zapis stanu przy zmianie dostępności
					if err := store.SetAvailabilityAndSave(asin, domain, product.Available); err != nil {
						log.Printf("[BŁĄD ZAPISU] %v", err)
					}

					if err := discNotifier.SendAvailabilityNotification(*product); err != nil {
						log.Printf("[BŁĄD NOTYFIKACJI] %v", err)
					}
				} else {
					log.Printf("[INFO] Status produktu %s bez zmian. Dostępny: %t, Cena: %s", asin, product.Available, product.Price)
				}

				jitter := time.Duration(rng.Intn(3000)+2000) * time.Millisecond
				time.Sleep(jitter)
			}
		} else {
			log.Println("[INFO] Brak produktów na liście monitorowania.")
		}

		log.Printf("[KONIEC CYKLU MONITORINGU] Następny monitoring za %d minut(y).", cfg.MonitorIntervalMinutes)
		time.Sleep(time.Duration(cfg.MonitorIntervalMinutes) * time.Minute)
	}
}
