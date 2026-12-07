package models

// Character représente la structure d'un personnage récupérée depuis l'API GenshinDB
type Character struct {
	Name        string          `json:"name"`
	Title       string          `json:"title"`
	ElementText string          `json:"elementText"`
	WeaponText  string          `json:"weaponText"`
	Rarity      int             `json:"rarity"`
	Images      CharacterImages `json:"images"`
}

type CharacterImages struct {
	FilenameIcon string `json:"filename_icon"`
}
