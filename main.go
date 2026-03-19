package main

import (
	"log"
	"fmt"
	"github.com/Mayakarsa-id/serp/internal/brave"
)

func main() {
	braveData, err := brave.Search("naveta candra", 0);
	if err != nil {
		log.Fatal(err)
	}
	for _, v := range braveData {
		fmt.Printf("Title: %s\n", v.Title)
		fmt.Printf("Url: %s\n", v.Url)
		fmt.Printf("Snippet: %s\n", v.Snippet)
		fmt.Println()
	}
}
