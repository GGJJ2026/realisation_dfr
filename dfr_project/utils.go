package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

// CalculateHash lit un fichier et génère une empreinte unique SHA-256.
// Si deux fichiers ont le même hash, ils sont strictement identiques.
func CalculateHash(filePath string) (string, error) {
	// 1. Ouverture du fichier
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// 2. Création de l'objet de hachage
	hash := sha256.New()

	// 3. Copie du contenu du fichier dans l'objet de hachage
	// io.Copy est efficace car il ne charge pas tout le fichier en RAM (important pour les gros fichiers)
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	// 4. Conversion du résultat en chaîne de caractères hexadécimale
	hashInBytes := hash.Sum(nil)
	return fmt.Sprintf("%x", hashInBytes), nil
}

// CompareFiles vérifie si deux fichiers sont identiques sans les lire entièrement si possible
func CompareFiles(path1, path2 string) (bool, error) {
	// Test rapide : comparaison des tailles
	info1, err1 := os.Stat(path1)
	info2, err2 := os.Stat(path2)
	
	if err1 != nil || err2 != nil {
		return false, nil // L'un des fichiers n'existe probablement pas
	}

	if info1.Size() != info2.Size() {
		return false, nil // Tailles différentes = fichiers différents
	}

	// Test profond : comparaison des Hashes
	hash1, _ := CalculateHash(path1)
	hash2, _ := CalculateHash(path2)

	return hash1 == hash2, nil
}
