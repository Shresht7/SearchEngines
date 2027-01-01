package main

import (
 	"encoding/json/v2"
 	"log"
	"os"
	"path/filepath"
)

type SearchEngines = map[string]SearchEngine

func loadConfigFile() (SearchEngines, error) {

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

	var searchEnginesConfiguration = make(SearchEngines)
	for _, engine := range searchEngines {
		searchEnginesConfiguration[engine.Shortcut] = engine
	}

	return searchEnginesConfiguration, nil
}
