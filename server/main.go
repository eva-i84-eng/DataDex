package main

import (
	"datadex/internal/handlers"
	"log"
	"net/http"
)

func main() {
	// Déclaration des routes
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/collection", handlers.CollectionHandler)
	http.HandleFunc("/details", handlers.DetailsHandler)
	http.HandleFunc("/search", handlers.SearchHandler)
	http.HandleFunc("/favorites", handlers.FavoritesHandler)
	http.HandleFunc("/about", handlers.AboutHandler)
	http.HandleFunc("/favorites/add", handlers.AddFavoriteHandler)
	http.HandleFunc("/favorites/remove", handlers.RemoveFavoriteHandler)

	// Service pour les fichiers statiques (CSS)
	http.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("css"))))

	// Lancement du serveur sur le port 8080
	log.Println("Serveur démarré sur http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Erreur lors du démarrage du serveur : ", err)
	}
}
