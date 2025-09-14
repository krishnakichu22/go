package main

import "fmt"

func main() {
	//var card string = "Ace of Spades"
	// card := "Ace of Spades"  // Letting the Go to find the Data Type 
	// card = "Five of Diamonds"
	cards := []string {newCard(),"Ace of Diamonds"}
	cards = append(cards, "Six of Spades")

	//fmt.Println(cards)
	for i, card := range cards{
		fmt.Println(i,card)
	}
}

func newCard() string {
	return "Five of Diamonds"
}


// Array fixed length of things
// An Slice that can grow or Shrink, Every element in a Slice should be in a same Data Type
