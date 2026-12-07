package handlers

import (
	"datadex/internal/api"
	"datadex/internal/models"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
)

var favoritesMu sync.Mutex

func loadCharacters(w http.ResponseWriter) ([]models.Character, bool) {
	characters, err := api.GetCharacters()
	if err != nil {
		log.Printf("Impossible de récupérer les personnages : %v", err)
		http.Error(w, "Le service des personnages est momentanément indisponible.", http.StatusBadGateway)
		return nil, false
	}
	return characters, true
}

func readFavorites() ([]models.Character, error) {
	fileData, err := os.ReadFile("favorites.json")
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if len(fileData) == 0 {
		return nil, nil
	}

	var favorites []models.Character
	if err := json.Unmarshal(fileData, &favorites); err != nil {
		return nil, err
	}
	return favorites, nil
}

func writeFavorites(favorites []models.Character) error {
	updatedData, err := json.MarshalIndent(favorites, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("favorites.json", updatedData, 0644)
}

// HomeHandler gère la page d'accueil (GET /)
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles(
		"templates/layouts/header.html",
		"templates/layouts/footer.html",
		"templates/index.html",
	)
	if err != nil {
		http.Error(w, "Erreur interne du serveur : "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "index.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// CollectionHandler gère la page collection (GET /collection)
func CollectionHandler(w http.ResponseWriter, r *http.Request) {
	characters, ok := loadCharacters(w)
	if !ok {
		return
	}

	tmpl, err := template.ParseFiles(
		"templates/layouts/header.html",
		"templates/layouts/footer.html",
		"templates/collection.html",
	)
	if err != nil {
		http.Error(w, "Erreur interne du serveur : "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "collection.html", characters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// DetailsHandler gère la page de détails d'une ressource (GET /details)
func DetailsHandler(w http.ResponseWriter, r *http.Request) {
	nameParam := r.URL.Query().Get("name")
	if nameParam == "" {
		http.Error(w, "Paramètre 'name' manquant", http.StatusBadRequest)
		return
	}

	characters, ok := loadCharacters(w)
	if !ok {
		return
	}

	var character models.Character
	found := false
	for _, char := range characters {
		if strings.EqualFold(char.Name, nameParam) {
			character = char
			found = true
			break
		}
	}

	if !found {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles(
		"templates/layouts/header.html",
		"templates/layouts/footer.html",
		"templates/details.html",
	)
	if err != nil {
		http.Error(w, "Erreur interne du serveur : "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "details.html", character)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// SearchHandler gère la page de recherche (GET /search)
func SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	queryLower := strings.ToLower(strings.TrimSpace(query))

	characters, ok := loadCharacters(w)
	if !ok {
		return
	}

	// Filtrage manuel en Go sur 2 propriétés : le nom et l'élément
	var filtered []models.Character
	if queryLower != "" {
		for _, char := range characters {
			if strings.Contains(strings.ToLower(char.Name), queryLower) ||
				strings.Contains(strings.ToLower(char.ElementText), queryLower) {
				filtered = append(filtered, char)
			}
		}
	}

	data := struct {
		Query      string
		Characters []models.Character
	}{
		Query:      query,
		Characters: filtered,
	}

	tmpl, err := template.ParseFiles(
		"templates/layouts/header.html",
		"templates/layouts/footer.html",
		"templates/search.html",
	)
	if err != nil {
		http.Error(w, "Erreur interne du serveur : "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "search.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// FavoritesHandler gère la page des favoris (GET /favorites)
func FavoritesHandler(w http.ResponseWriter, r *http.Request) {
	favoritesMu.Lock()
	favorites, err := readFavorites()
	favoritesMu.Unlock()
	if err != nil {
		log.Printf("Impossible de lire favorites.json : %v", err)
		http.Error(w, "Impossible de lire les favoris.", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles(
		"templates/layouts/header.html",
		"templates/layouts/footer.html",
		"templates/favorites.html",
	)
	if err != nil {
		http.Error(w, "Erreur interne du serveur : "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "favorites.html", favorites)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// AboutHandler gère la page à-propos, documentation et FAQ (GET /about)
func AboutHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles(
		"templates/layouts/header.html",
		"templates/layouts/footer.html",
		"templates/about.html",
	)
	if err != nil {
		http.Error(w, "Erreur interne du serveur : "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "about.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// AddFavoriteHandler gère l'ajout d'une ressource aux favoris (POST /favorites/add)
func AddFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	nameParam := r.FormValue("name")
	if nameParam == "" {
		http.Error(w, "Paramètre 'name' manquant", http.StatusBadRequest)
		return
	}

	characters, ok := loadCharacters(w)
	if !ok {
		return
	}

	var charToAdd models.Character
	found := false

	for _, char := range characters {
		if strings.EqualFold(char.Name, nameParam) {
			charToAdd = char
			found = true
			break
		}
	}

	if !found {
		http.NotFound(w, r)
		return
	}

	favoritesMu.Lock()
	defer favoritesMu.Unlock()

	favorites, err := readFavorites()
	if err != nil {
		log.Printf("Impossible de lire favorites.json : %v", err)
		http.Error(w, "Impossible de lire les favoris.", http.StatusInternalServerError)
		return
	}

	alreadyExists := false
	for _, fav := range favorites {
		if strings.EqualFold(fav.Name, charToAdd.Name) {
			alreadyExists = true
			break
		}
	}

	if !alreadyExists {
		favorites = append(favorites, charToAdd)
		if err := writeFavorites(favorites); err != nil {
			log.Printf("Impossible d'écrire favorites.json : %v", err)
			http.Error(w, "Impossible d'enregistrer le favori.", http.StatusInternalServerError)
			return
		}
	}

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/collection"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

// RemoveFavoriteHandler gère la suppression d'une ressource des favoris (POST /favorites/remove)
func RemoveFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	nameParam := r.FormValue("name")
	if nameParam == "" {
		http.Error(w, "Paramètre 'name' manquant", http.StatusBadRequest)
		return
	}

	favoritesMu.Lock()
	defer favoritesMu.Unlock()

	favorites, err := readFavorites()
	if err != nil {
		log.Printf("Impossible de lire favorites.json : %v", err)
		http.Error(w, "Impossible de lire les favoris.", http.StatusInternalServerError)
		return
	}

	var updatedFavorites []models.Character
	for _, fav := range favorites {
		if !strings.EqualFold(fav.Name, nameParam) {
			updatedFavorites = append(updatedFavorites, fav)
		}
	}

	if err := writeFavorites(updatedFavorites); err != nil {
		log.Printf("Impossible d'écrire favorites.json : %v", err)
		http.Error(w, "Impossible de mettre à jour les favoris.", http.StatusInternalServerError)
		return
	}

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/favorites"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}
