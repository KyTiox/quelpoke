package main

import (
	"context"
	"crypto/sha1"
	"embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

//go:embed index.tmpl.html
var indexTemplateFS embed.FS

// names caches the pokemon names, so pokeapi is called once per pokemon
var names sync.Map

var client = http.Client{Timeout: 5 * time.Second}

type indexTemplateParams struct {
	PokemonID   uint64
	PokemonName string
	Name        string
	Version     string
}

// env return environment value or default if not exists
func env(name string, def string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return def
}

func main() {
	initLoki()
	listen := fmt.Sprintf("%s:%s", env("ADDR", "0.0.0.0"), env("PORT", "8080"))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", measure(index))
	mux.HandleFunc("GET /metrics", metrics)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })
	server := &http.Server{Addr: listen, Handler: mux}

	// on SIGTERM, finish the current requests before leaving
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	go func() {
		log.Printf("starting quelpoke app on http://%s", listen)
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal("failed to listen and serve:", err)
		}
	}()
	<-ctx.Done()
	log.Println("stopping quelpoke app")
	timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	server.Shutdown(timeout)
}

// index renders the index template. It takes name in query parameters
func index(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	name := r.URL.Query().Get("name")
	tmpl, err := template.New("").ParseFS(indexTemplateFS, "*")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println("[ERR] failed to parse embed fs:", err)
		return
	}

	params := indexTemplateParams{
		PokemonID: pokemonID(name, 151),
		Name:      name,
		Version:   env("VERSION", "dev"),
	}
	params.PokemonName, err = pokemonName(params.PokemonID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println("[ERR] failed to get pokemon name:", err)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "index.tmpl.html", params); err != nil {
		log.Println("[ERR] failed to execute index template:", err)
		return
	}

	// never log the name: it is personal data
	if name != "" {
		log.Printf("generated page in %s with pokemon id: %d", time.Since(start), params.PokemonID)
	}
}

// pokemonID computes the sha1 sum of the name and return
// the modulo by m (m is the maximum pokemon id)
func pokemonID(name string, m uint64) uint64 {
	hasher := sha1.New()
	hasher.Write([]byte(name))
	return binary.BigEndian.Uint64(hasher.Sum(nil))%m + 1
}

func pokemonName(id uint64) (string, error) {
	if name, ok := names.Load(id); ok {
		return name.(string), nil
	}

	resp, err := client.Get(fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%d", id))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("pokeapi returned %s", resp.Status)
	}

	var poke struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&poke); err != nil {
		return "", err
	}
	names.Store(id, poke.Name)
	return poke.Name, nil
}
