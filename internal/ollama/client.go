package ollama

func NewOllamaClient(url string) OllamaClient {
	return &Client{url: url}
}
