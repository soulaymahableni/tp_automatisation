package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	src := "/etc"
	dst := "/tmp/backup.zip"

	// Crée le fichier ZIP
	out, err := os.Create(dst)
	if err != nil {
		panic(err)
	}
	defer out.Close()

	// Crée un writer ZIP
	zw := zip.NewWriter(out)
	defer zw.Close()

	// Parcours récursif du dossier src
	filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}

		// Nom relatif pour l'archive
		rel, _ := filepath.Rel("/", path)

		// Ouvre le fichier source
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()

		// Crée l'entrée dans l'archive
		w, err := zw.Create(rel)
		if err != nil {
			return nil
		}

		// Copie le contenu du fichier dans l'archive
		_, err = io.Copy(w, f)
		return nil
	})

	fmt.Println("Archive créée:", dst)
}
