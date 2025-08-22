package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	fmt.Println("🧹 Image Cleaner - Delete old images")

	// Change this path to the folder you want to clean
	folderPath := "/Users/kinjalk/Downloads"

	files, err := os.ReadDir(folderPath)
	if err != nil {
		log.Fatal(err)
	}

	imageExts := map[string]bool{
		"jpg":  true,
		"jpeg": true,
		"png":  true,
		"gif":  true,
		"bmp":  true,
		"tiff": true,
		"webp": true,
		"heic": true,
	}

	// Cutoff time (7 days ago)
	sevenDaysAgo := time.Now().Add(-7 * 24 * time.Hour)

	for _, entry := range files {
		if entry.IsDir() {
			continue
		}

		fileName := entry.Name()
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(fileName), "."))

		if !imageExts[ext] {
			continue
		}

		fileInfo, err := entry.Info()
		if err != nil {
			log.Println("Error getting file info:", err)
			continue
		}

		modTime := fileInfo.ModTime()

		if modTime.Before(sevenDaysAgo) {
			filePath := filepath.Join(folderPath, fileName)
			err := os.Remove(filePath)
			if err != nil {
				log.Println("Error deleting:", filePath, err)
			} else {
				fmt.Println("Deleted:", filePath)
			}
		}
	}
}
