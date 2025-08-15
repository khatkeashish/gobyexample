package url_test

import (
	"fmt"
	"log"
	"url/url"
)

func ExampleParse() {
	uri, err := url.Parse("https://github.com/khatkeashish")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(uri)
	// Output:
	// https://github.com/khatkeashish
}
