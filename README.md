# 🎯 Amazon Item Notifier

Bot monitorujący Amazon, który wysyła powiadomienia na Discorda o nowych produktach i zmianach dostępności. Działa na wielu domenach jednocześnie (pl, de, fr, itd.) i obsługuje zarówno wyszukiwanie frazowe jak i śledzenie konkretnych URL-i.

## ✨ Funkcje

- **🔍 Wyszukiwanie nowości** — cyklicznie przeszukuje Amazon pod podaną frazę i zgłasza nowe produkty
- **📦 Monitoring dostępności** — śledzi konkretne URL-e i powiadamia gdy produkt staje się dostępny lub niedostępny
- **🔔 Powiadomienia Discord** — rich embedy z miniaturą, ceną, domeną i oznaczeniem użytkownika
- **🔄 Hot-reload konfiguracji** — zmiany w `config.json` są wczytywane bez restartu bota
- **🌍 Wiele domen** — równoległe śledzenie amazon.pl, amazon.de, amazon.fr i innych

---

## 📥 Pobranie skompilowanej wersji

Gotowe pliki binarne są dostępne w zakładce **Releases** na GitHubie:

➡️ **[https://github.com/Gookuruto-dev/Item_notifier/releases/latest](https://github.com/Gookuruto-dev/Item_notifier/releases/latest)**

| System | Plik |
|--------|------|
| 🪟 Windows 64-bit | `sniper-windows-amd64.exe` |
| 🐧 Linux 64-bit | `sniper-linux-amd64` |
| 🍎 macOS ARM (M1/M2/M3) | `sniper-darwin-arm64` |

> Pliki są automatycznie budowane przez GitHub Actions przy każdym pushu do `main`.
> Status builda: [![Build](https://github.com/Gookuruto-dev/Item_notifier/actions/workflows/build.yml/badge.svg)](https://github.com/Gookuruto-dev/Item_notifier/actions/workflows/build.yml)

---

## 🚀 Szybki start

### 1. Pobierz plik binarny

Pobierz odpowiednią wersję z [Releases](https://github.com/Gookuruto-dev/Item_notifier/releases/latest) i umieść go w dowolnym folderze.

**Windows:**
```
sniper-windows-amd64.exe
```

**Linux / macOS** — nadaj uprawnienia do uruchamiania:
```bash
chmod +x sniper-linux-amd64
```

---

### 2. Stwórz Discord Webhook

1. Wejdź na swój serwer Discord
2. Kliknij prawym na kanał → **Edytuj kanał** → **Integracje** → **Webhooki**
3. Kliknij **Nowy Webhook**, ustaw nazwę i kliknij **Kopiuj URL webhooka**

---

### 3. Utwórz plik konfiguracyjny

W **tym samym folderze** co plik binarny utwórz plik `config.json`.
Możesz użyć poniższego szablonu:

```json
{
  "search_interval_minutes": 15,
  "monitor_interval_minutes": 5,
  "discord_webhook_url": "https://discord.com/api/webhooks/TWOJE_ID/TWOJ_TOKEN",
  "discord_user_mention": "@TwojaNazwa",
  "enable_search": true,
  "enable_monitor": true,
  "domains": [
    "pl",
    "de"
  ],
  "search_queries": [
    "hasbro beyblade"
  ],
  "monitored_urls": [
    "https://www.amazon.pl/dp/B0H29KKBCY",
    "https://www.amazon.de/dp/B0H1RD8STQ"
  ]
}
```

---

### 4. Uruchom bota

**Windows:**
```cmd
sniper-windows-amd64.exe
```

**Linux:**
```bash
./sniper-linux-amd64
```

**macOS:**
```bash
./sniper-darwin-arm64
```

Bot zaloguje informację o uruchomieniu i zacznie działać w tle. Możesz go zatrzymać przez `Ctrl+C`.

---

## ⚙️ Konfiguracja

Wszystkie opcje w `config.json`:

| Pole | Typ | Opis | Domyślnie |
|------|-----|------|-----------|
| `search_interval_minutes` | `int` | Co ile minut uruchamiane jest wyszukiwanie nowości | `15` |
| `monitor_interval_minutes` | `int` | Co ile minut sprawdzana jest dostępność produktów z listy | `5` |
| `discord_webhook_url` | `string` | URL webhooka Discord do wysyłania powiadomień | *(wymagane)* |
| `discord_user_mention` | `string` | Nazwa użytkownika do oznaczenia w wiadomości (np. `@Gokuruto`) | *(opcjonalne)* |
| `enable_search` | `bool` | Włącza/wyłącza moduł wyszukiwania nowości | `true` |
| `enable_monitor` | `bool` | Włącza/wyłącza moduł monitorowania dostępności | `true` |
| `domains` | `[]string` | Lista domen Amazon do przeszukiwania (np. `"pl"`, `"de"`, `"fr"`) | `["pl"]` |
| `search_queries` | `[]string` | Lista fraz do wyszukiwania nowości | *(wymagane dla search)* |
| `monitored_urls` | `[]string` | Lista URL-i produktów Amazon do monitorowania dostępności | *(wymagane dla monitor)* |

### Obsługiwane domeny Amazon

`pl` · `de` · `fr` · `es` · `it` · `co.uk` · `com` · `nl` · `se` · `com.be`

### Wyłączanie modułów

Możesz wyłączyć dowolny moduł **bez restartu bota** — wystarczy edytować `config.json`:

```json
"enable_search": false,   // wyłącza wyszukiwanie nowości
"enable_monitor": false   // wyłącza monitoring dostępności
```

---

## 📁 Struktura plików

Po pierwszym uruchomieniu bot automatycznie utworzy `state.json` — **nie usuwaj tego pliku**, ponieważ przechowuje historię widzianych produktów (uniknięcie duplikatów powiadomień) oraz ostatnie statusy dostępności.

```
📁 folder/
 ├── sniper-windows-amd64.exe   ← plik binarny
 ├── config.json                ← Twoja konfiguracja (musisz utworzyć)
 └── state.json                 ← stan bota (tworzony automatycznie)
```

> ⚠️ `config.json` i `state.json` są prywatne — **nie commituj ich** do publicznych repozytoriów.

---

## 🔔 Przykładowe powiadomienia Discord

**Nowy produkt znaleziony:**
> 🚀 **Wykryto Nowość Hasbro Beyblade!**
> Hasbro Beyblade X BX-00 ...
> Domena: `amazon.de` | ASIN: `B0XXXXXX` | Cena: `29,99 €`

**Zmiana dostępności:**
> 🟢 **Produkt z listy stał się DOSTĘPNY!**
> Hasbro Beyblade X BX-21 ...
> Domena: `amazon.pl` | ASIN: `B0YYYYYY` | Cena: `149,99 zł`

---

## 🛠️ Budowanie ze źródeł

Wymagany [Go 1.21+](https://go.dev/dl/).

```bash
git clone https://github.com/Gookuruto-dev/Item_notifier.git
cd Item_notifier
go build -o sniper ./cmd/sniper
./sniper
```

---

## 🐧 Uruchamianie jako usługa systemowa (Linux)

Aby bot działał w tle i restartował się automatycznie:

```bash
sudo nano /etc/systemd/system/amazon-sniper.service
```

```ini
[Unit]
Description=Amazon Item Notifier
After=network.target

[Service]
WorkingDirectory=/opt/amazon-sniper
ExecStart=/opt/amazon-sniper/sniper-linux-amd64
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable amazon-sniper
sudo systemctl start amazon-sniper
sudo systemctl status amazon-sniper
```
