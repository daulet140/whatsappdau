# whatsappdau

[![CI](https://github.com/daulet140/whatsappdau/actions/workflows/ci.yml/badge.svg)](https://github.com/daulet140/whatsappdau/actions/workflows/ci.yml) [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE) [![Go Reference](https://pkg.go.dev/badge/github.com/daulet140/whatsappdau.svg)](https://pkg.go.dev/github.com/daulet140/whatsappdau)

A lightweight Go client for the [WhatsApp Business Cloud API](https://developers.facebook.com/docs/whatsapp/cloud-api) (Meta Graph API).
Built for chat-bot backends: send text, interactive menus, media and locations, mark messages as read and download incoming media.

## Install

```shell
go get github.com/daulet140/whatsappdau@latest
```

## Quick start

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/daulet140/whatsappdau"
)

func main() {
	// Messages endpoint of your WhatsApp Business phone number:
	// https://graph.facebook.com/v17.0/<PHONE_NUMBER_ID>/messages
	apiURL := os.Getenv("WHATSAPP_API_URL")

	wa := whatsappdau.NewWhatsappClient(
		context.Background(),
		apiURL,
		os.Getenv("WHATSAPP_ACCESS_TOKEN"),
		&http.Client{Timeout: 10 * time.Second},
	)

	if _, err := wa.SendMessage("77010000000", "Hello from whatsappdau"); err != nil {
		log.Fatal(err)
	}

	// Interactive list menu
	_, err := wa.SendInteractiveList("77010000000", "Choose a tour", "Open menu", []whatsappdau.ListItem{
		{ID: "almaty", Title: "Almaty", Description: "City tour"},
		{ID: "charyn", Title: "Charyn Canyon", Description: "One-day trip"},
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

## Features

| Area | Methods |
|------|---------|
| Text | `SendMessage` |
| Interactive | `SendInteractiveList`, `SendInteractiveButtons` (reply / URL buttons) |
| Media | `SendImageToWhatsApp`, `SendAudioToWhatsApp`, `GetMediaURL`, `DownloadMedia` |
| Location | `SendWhatsAppLocation` |
| Status | `MessageRead` |

The client is exposed through the `Whatsapp` interface, so it is easy to mock in your service tests.

## Testing

```shell
go test ./...
```

Tests run against an `httptest` server, no real credentials needed.
