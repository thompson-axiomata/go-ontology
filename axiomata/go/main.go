// Thompson Axiomata LLC — Brent Alexander Thompson

// Load ontology files into an Oxigraph server and run the sample queries.
// Start one: docker run --rm -p 7878:7878 ghcr.io/oxigraph/oxigraph serve --bind 0.0.0.0:7878
// Then: go run axiomata/go/main.go FILE [FILE ...]
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

const server = "http://localhost:7878"

func post(path, contentType, file string) string {
	body, err := os.Open(file)
	if err != nil {
		log.Fatal(err)
	}
	defer body.Close()
	req, err := http.NewRequest("POST", server+path, body)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "text/tab-separated-values")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		log.Fatalf("%s: %s %s", file, res.Status, out)
	}
	return string(out)
}

func main() {
	types := map[string]string{".ttl": "text/turtle", ".nt": "application/n-triples"}
	for _, file := range os.Args[1:] {
		contentType, ok := types[filepath.Ext(file)]
		if !ok {
			contentType = "application/rdf+xml"
		}
		post("/store?default", contentType, file)
	}
	for _, name := range []string{"branches", "relations"} {
		fmt.Printf("\n%s\n%s", name, post("/query", "application/sparql-query", "axiomata/"+name+".rq"))
	}
}
