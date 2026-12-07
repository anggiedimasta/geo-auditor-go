package geo

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type FetcherRepository interface {
	FetchHTML(baseURL string) (string, error)
	FetchText(baseURL, path string) (string, error)
}

type fetcherRepository struct {
	client *http.Client
}

func NewFetcherRepository() FetcherRepository {
	return &fetcherRepository{
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (r *fetcherRepository) FetchHTML(baseURL string) (string, error) {
	resp, err := r.client.Get(baseURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (r *fetcherRepository) FetchText(baseURL, path string) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	u.Path = path
	resp, err := r.client.Get(u.String())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func NormalizeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		raw = "https://" + raw
	}
	return strings.TrimRight(raw, "/")
}
