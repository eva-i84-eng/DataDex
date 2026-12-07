package api

import (
	"datadex/internal/models"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const apiURL = "https://genshin-db-api.vercel.app/api/v5/characters?query=names&matchCategories=true&verboseCategories=true&resultLanguage=french"

var (
	cacheMu          sync.Mutex
	cachedCharacters []models.Character
	cacheLoaded      bool
	httpClient       = &http.Client{Timeout: 15 * time.Second}
)

func GetCharacters() ([]models.Character, error) {
	cacheMu.Lock()
	defer cacheMu.Unlock()

	if cacheLoaded {
		return cachedCharacters, nil
	}

	characters, err := fetchCharacters(httpClient, apiURL)
	if err != nil {
		return nil, err
	}

	cachedCharacters = characters
	cacheLoaded = true
	return cachedCharacters, nil
}

func fetchCharacters(client *http.Client, endpoint string) ([]models.Character, error) {
	resp, err := client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("requête vers l'API GenshinDB : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("l'API GenshinDB a répondu avec le statut %s", resp.Status)
	}

	var characters []models.Character
	if err := json.NewDecoder(resp.Body).Decode(&characters); err != nil {
		return nil, fmt.Errorf("décodage de la réponse GenshinDB : %w", err)
	}

	return characters, nil
}
