package main

import "fmt"

func main() {
	languages := []string{"Go", "TypeScript"}
	languages = append(languages, "Rust")

	fmt.Println("all languages:", languages)
	fmt.Println("length:", len(languages))

	for index, language := range languages {
		fmt.Println("item:", index, language)
	}

	frontendLanguages := languages[1:]
	fmt.Println("frontend-like comparison slice:", frontendLanguages)
}
