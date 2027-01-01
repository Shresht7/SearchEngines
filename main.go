package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func main() {

	// Ensure that we have a query
	if len(os.Args) <= 2 {
		fmt.Println("usage: search-engine <engine> <query>")
		return
	}

	// Load the user's configured search engines
	searchEngines, err := loadConfigFile()
	if err != nil {
		panic(err)
	}

	// Determine the engine to use from the first argument
	engine := os.Args[1]

	// Get the corresponding Search Engine
	searchEngine, ok := searchEngines[engine]
	if !ok {
		panic(err)
	}

	// Collect the args into a single query string
	query := strings.Join(os.Args[2:], " ")

	// URL encode the query
	urlEncodedQuery := url.QueryEscape(query)

	// Replace the %s placeholder with the encoded query
	searchQueryUrl := strings.Replace(searchEngine.Url, "%s", urlEncodedQuery, -1)

	fmt.Println(searchQueryUrl)
	// openURL(searchQueryUrl)
}

// Launch the given `url` in the default browser
func openURL(rawUrl string) error {

	// Ensure that the argument can be parsed as a valid url
	parsed, err := url.ParseRequestURI(rawUrl)
	if err != nil {
		panic(err)
	}

	// Determine the appropriate cmd to execute
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", parsed.String())
	case "darwin":
		cmd = exec.Command("open", parsed.String())
	case "windows":
		// Avoid `cmd /c start` argument/ampersand pitfalls by calling `rundll32` directly
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", parsed.String())
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	// Execute the cmd to launch the url
	return cmd.Start()
}
