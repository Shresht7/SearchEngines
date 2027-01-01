package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

func main() {

	// Ensure that we have a query
	if len(os.Args) <= 1 {
		fmt.Println("usage: search-engine <query>")
		return
	}

	// Collect the args into a single query string
	query := strings.Join(os.Args[1:], " ")

	// URL encode the query
	urlEncodedQuery := url.QueryEscape(query)

	// The search engine url
	searchEngineUrl := "https://google.com/search?q=%s"

	// Replace the %s placeholder with the encoded query
	searchQueryUrl := strings.Replace(searchEngineUrl, "%s", urlEncodedQuery, -1)

	fmt.Println(searchQueryUrl)

}
