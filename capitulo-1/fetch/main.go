package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func fixUrl(url string) string {
	hasPrefixHttps := strings.HasPrefix(url, "https://")

	if !hasPrefixHttps {
		return fmt.Sprintf("https://%s", url)
	}

	return url
}

func main() {
	for _, url := range os.Args[1:] {

		urlFixed := fixUrl(url)

		resp, err := http.Get(urlFixed)

		if err != nil {
			fmt.Fprintf(os.Stderr, "fetch: %v\n", err)
			os.Exit(1)
		}
		// aqui copia tudo para a memoria
		// b, err := io.ReadAll(resp.Body)

		// aqui ler pequenos blocos, entao economiza memoria
		_, err = io.Copy(os.Stdout, resp.Body)
		resp.Body.Close()

		if err != nil {
			fmt.Fprintf(os.Stderr, "fetch: reading %s: %v\n", url, err)
			os.Exit(1)
		}
		// saida do io.ReadAll que copia tudo para a memoria
		// fmt.Printf("%s", b)
		fmt.Printf("Status request: %d\n", resp.StatusCode)
	}
}
