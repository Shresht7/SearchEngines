# Search Engines

A command-line interface for searching the web using search-engines

## Configuration

The configuration lives in `~/.config/SearchEngines/SearchEngines.json`

```json
[
	{
		"name": "Google",
		"shortcut": "google",
		"url": "https://google.com/search?q=%s"
	},
	{
		"name": "GitHub",
		"shortcut": "github",
		"url": "https://github.com/search?q=%sref=opensearch"
	}
]
```

See the example [`SearchEngines.json`](./SearchEngines.json) file.

## License

This project is licensed under the [MIT LICENSE](./LICENSE). See [LICENSE](./LICENSE) file for more details
