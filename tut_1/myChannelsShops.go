package main

import (
	"fmt"
	"math/rand"
	"time"
)

var MAX_PRICE_SHOES float32 = 100.0

func main() {
	// channel
	var shopChannels = make(chan ShopAndPrice)
	var websites = []string{"web1.com", "web2.com", "web3.com"}
	for _, v := range websites {
		var sp ShopAndPrice

		sp.website = v
		go checkingPrice(sp, shopChannels)
	}
	sendMessage(shopChannels)

}

func checkingPrice(sp ShopAndPrice, sc chan ShopAndPrice) {
	fmt.Printf("cheching now %s \n", sp.website)
	for {
		time.Sleep(time.Second * 1)
		var price = rand.Float32() * 1000
		fmt.Printf("checking  %s  Price %v \n", sp.website, price)
		if price <= MAX_PRICE_SHOES {
			sp.price = price
			fmt.Printf("found   %s  Price %v \n", sp.website, sp.price)
			sc <- sp
		}
	}
}

func sendMessage(shopP chan ShopAndPrice) {

	fmt.Printf("\n found a good price in %v \n", <-shopP)
}

type ShopAndPrice struct {
	website string
	price   float32
}
