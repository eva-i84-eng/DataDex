# DataDex
Un site web qui exploite une API pour récupérer des données dans l’objectif de l'alimenter en contenu. Il exploite 3 Endpoints différents d’une API, mais implémente différentes fonctionnalités.




emploi du temps : 
Semaine 1 : Exploration, Conception et Socle Go 
Lundi 7 décembre (20 min) :Création du dépôt Git, initialisation du module Go (go mod init datadex) et mise en place du fichier .gitignore.

Mardi 8 décembre (20 min) :Test des endpoints de l'API Genshin dans ton navigateur (ou Postman) et validation du choix de l'API.

Mercredi 9 décembre (20 min) :Conception : liste tes routes et esquisse la structure des pages (accueil, collection, détails, etc.).
Jeudi 10 décembre (20 min) :Socle Go : création de main.go, configuration du serveur HTTP et mise en place des layouts communs (header.html et footer.html).
Vendredi 11 décembre (20 min) :Connexion API : écriture du client HTTP en Go (client.go) pour récupérer les données JSON et intégration d'une gestion basique des erreurs (API hors ligne).


Semaine 2 : Développement des fonctionnalités obligatoires (Partie 1)
Lundi 14 décembre (20 min) :Création d'une nouvelle branche Git pour la page collection et affichage des données brutes de l'API dans le template HTML.
Mardi 15 décembre (20 min) :Développement de la fonctionnalité FT3 (Pagination) côté Go : gestion dynamique du nombre d'éléments par page (10, 20, 30).
Mercredi 16 décembre (20 min) :Création d'une nouvelle branche pour la recherche. Implémentation à la main en Go de la fonctionnalité FT1 (Recherche) sur au moins deux propriétés (ex. nom et élément).
Jeudi 17 décembre (20 min) :Création d'une nouvelle branche pour les filtres. Implémentation à la main en Go de la fonctionnalité FT2 (Filtres cumulables sur 3 propriétés).
Vendredi 18 décembre (20 min) :Fusion propre des branches de recherche et filtres sur la branche principale (main) avec des commits respectant les Conventional Commits.


Semaine 3 : Favoris, Pages restantes et Finitions
Lundi 21 décembre (20 min) :Implémentation de la fonctionnalité FT4 (Favoris) : écriture de la logique de sauvegarde et de suppression dans le fichier favorites.json côté serveur.
Mardi 22 décembre (20 min) :Création de la page détails (ressource spécifique) et de la page favoris (favorites.html).
Mercredi 23 décembre (20 min) :Création de la page À-propos (about.html) intégrant la FAQ demandée dans le sujet (difficultés, fierté, apprentissages).
Jeudi 24 décembre (20 min) :Implémentation des pages d'erreur personnalisées (ex: erreur 404, service indisponible).
Vendredi 25 décembre : (Pas de travail - Jour férié / Weekend)


Semaine 4 : Tests, Documentation et Rendu final
Lundi 28 décembre (20 min) :Phase de test des cas limites demandés : aucun résultat, valeurs de pagination invalides, routes inexistantes et simulation d'une API hors ligne.
Mardi 29 décembre (20 min) :Amélioration du design (CSS) pour s'assurer que l'interface est user-friendly et en accord avec l'univers Genshin Impact.
Mercredi 30 décembre (20 min) :Rédaction complète du fichier README.md à la racine (présentation, installation, description des routes et de l'API).
Jeudi 31 décembre (20 min) :Vérification finale : clone le projet dans un nouveau dossier pour s'assurer qu'il se lance proprement de zéro, nettoyage des derniers commits Git et push final sur le dépôt distant.