package main

import (
	"fmt"
	"log"
	"url/url"
)

func main() {
	uri, err := url.Parse("https://vi.stackexchange.com/questions/41934/prevent-neovim-from-overwriting-system-clipboard-while-cutting-copying-or-delet")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Scheme: ", uri.Scheme)
	fmt.Println("Host: ", uri.Host)
	fmt.Println("Path: ", uri.Path)
	fmt.Println(uri)
}
