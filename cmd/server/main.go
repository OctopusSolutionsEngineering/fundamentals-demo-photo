package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
)

var (
	version     = getEnv("APP_VERSION", "dev")
	image       = getEnv("APP_IMAGE", "unknown")
	textColor   = getEnv("TEXT_COLOR", "#FFFFFF")
	bgColor     = getEnv("BG_COLOR", "#2C3E50")
	port        = getEnv("PORT", "8080")
	service     = getEnv("SERVICE_NAME", "Photo")
	environment = getEnv("OCTOPUS_ENVIRONMENT", "unknown")
	site        = getEnv("OCTOPUS_SITE", "unknown")
)

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{.Service}}</title>
<style>
  * { margin: 0; padding: 0; box-sizing: border-box; }
  body {
    font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
    background-color: {{.BgColor}};
    color: {{.TextColor}};
    display: flex; justify-content: center; align-items: center;
    min-height: 100vh; padding: 20px;
  }
  .container { text-align: center; max-width: 800px; width: 100%; }
  h1 { font-size: 3rem; margin-bottom: 2rem; }
  .info-card { background: rgba(255,255,255,0.1); border-radius: 15px; padding: 1.5rem; margin: 1rem 0; }
  .info-label { font-size: 0.9rem; opacity: 0.8; margin-bottom: 0.5rem; text-transform: uppercase; letter-spacing: 2px; }
  .info-value { font-size: 1.5rem; font-weight: bold; word-break: break-all; }
</style>
</head>
<body>
<div class="container">
  <h1>{{.Service}}</h1>
  <div class="info-card"><div class="info-label">Environment</div><div class="info-value">{{.Environment}}</div></div>
  <div class="info-card"><div class="info-label">Site</div><div class="info-value">{{.Site}}</div></div>
  <div class="info-card"><div class="info-label">Version</div><div class="info-value">{{.Version}}</div></div>
  <div class="info-card"><div class="info-label">Container image</div><div class="info-value">{{.Image}}</div></div>
  <div class="info-card"><div class="info-label">Pod</div><div class="info-value">{{.Hostname}}</div></div>
</div>
</body>
</html>
`

type PageData struct {
	Service     string
	Environment string
	Site        string
	Version     string
	Image       string
	TextColor   string
	BgColor     string
	Hostname    string
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	data := PageData{
		Service:     service,
		Environment: environment,
		Site:        site,
		Version:     version,
		Image:       image,
		TextColor:   textColor,
		BgColor:     bgColor,
		Hostname:    hostname,
	}

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		log.Printf("Template parsing error: %v", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Template execution error: %v", err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"healthy","version":"%s"}`, version)
}

func main() {
	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/healthz", handleHealth)
	http.HandleFunc("/ready", handleHealth)

	addr := ":" + port
	log.Printf("Starting server on %s", addr)
	log.Printf("Version: %s", version)
	log.Printf("Image: %s", image)
	log.Printf("Text Color: %s", textColor)
	log.Printf("Background Color: %s", bgColor)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
