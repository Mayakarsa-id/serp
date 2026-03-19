package main

import (
	"log"
	"fmt"
	// "github.com/Mayakarsa-id/serp/internal/brave"
	"github.com/Mayakarsa-id/serp/internal/ddg"
)

func main() {
	// braveData, err := brave.Search("naveta candra", 0);
	ddgData, err := ddg.Search("naveta candra");
	if err != nil {
		log.Fatal(err)
	}
	for _, v := range ddgData {
		fmt.Printf("Title: %s\n", v.Title)
		fmt.Printf("Url: %s\n", v.Url)
		fmt.Printf("Snippet: %s\n", v.Snippet)
		fmt.Println()
	}
}
