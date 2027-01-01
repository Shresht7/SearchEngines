package main

import (
 	"encoding/json/v2"
 	"log"
	"os"
	"path/filepath"
)

func loadConfigFile() ([]SearchEngine, error) {

	homedir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	cfgFilePath := filepath.Join(homedir, ".config", "SearchEngines", "SearchEngines.json")

	cfgFile, err := os.Open(cfgFilePath)
	if err != nil {
		panic(err)
	}
	defer cfgFile.Close()

	var searchEngines []SearchEngine
	if err := json.UnmarshalRead(cfgFile, &searchEngines); err != nil {
		log.Fatalf("Unable to parse JSON: %v", err)
	}

	return searchEngines, nil
}
