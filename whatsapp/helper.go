package whatsapp

import (
	"os"
	"path/filepath"
)

func getWakaruDir() string {
	configDir, err := os.UserConfigDir()

	if err != nil {
		panic("Gagal menemukan folder config OS!")
	}

	wakaruDir := filepath.Join(configDir, "wakaru")
	os.MkdirAll(wakaruDir, os.ModePerm)

	return wakaruDir
}
