// Package config loads typed web settings from environment variables.
package config

import (
	"fmt"
	"net/url"
)

const (
	defaultPort   = "3000"
	defaultAPIURL = "http://localhost:8080"
)

// Config holds the settings the web needs to start.
type Config struct {
	Port         string
	APIURL       *url.URL
	CookieSecure bool
}

// Load reads settings through getenv so callers and tests control the source.
func Load(getenv func(string) string) (Config, error) {
	port := getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	raw := getenv("API_URL")
	if raw == "" {
		raw = defaultAPIURL
	}
	apiURL, err := parseAPIURL(raw)
	if err != nil {
		return Config{}, err
	}

	secure, err := parseCookieSecure(getenv("COOKIE_SECURE"))
	if err != nil {
		return Config{}, err
	}

	return Config{Port: port, APIURL: apiURL, CookieSecure: secure}, nil
}

func parseCookieSecure(raw string) (bool, error) {
	switch raw {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	}
	return false, fmt.Errorf("config: COOKIE_SECURE %q must be true or false", raw)
}

func parseAPIURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("config: API_URL %q must be an absolute http or https URL", raw)
	}
	return u, nil
}
