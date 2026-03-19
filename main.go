package main

import (
	"log"
	"fmt"
	// "github.com/Mayakarsa-id/serp/internal/brave"
	// "github.com/Mayakarsa-id/serp/internal/ddg"
	"github.com/Mayakarsa-id/serp/internal/yahoo"
)

func main() {
	// braveData, err := brave.Search("naveta candra", 0);
	// ddgData, err := ddg.Search("naveta candra");
	yahooData, err := yahoo.Search("naveta candra", 0);
	if err != nil {
		log.Fatal(err)
	}
	for _, v := range yahooData {
		fmt.Printf("Title: %s\n", v.Title)
		fmt.Printf("Url: %s\n", v.Url)
		fmt.Printf("Snippet: %s\n", v.Snippet)
		fmt.Println()
	}
}
