package main

import (
	"fmt"
	"math/rand"
	"time"
)

var MAX_PRICE_SHOES float32 = 100.0

func main() {
	// channel
	var chikenChannels = make(chan ShopAndPrice)
	var beefChannels = make(chan ShopAndPrice)
	var websites = []string{"web1.com", "web2.com", "web3.com"}
	for _, v := range websites {
		var sp ShopAndPrice
		sp.website = v
		go checkingChikenPrice(sp, chikenChannels)
		go checkingBeefPrice(sp, beefChannels)
	}
	sendMessage(beefChannels, chikenChannels)

}

func checkingBeefPrice(sp ShopAndPrice, sc chan ShopAndPrice) {
	fmt.Printf("cheching now %s \n", sp.website)
	for {
		time.Sleep(time.Second * 1)
		var price = rand.Float32() * 1000
		fmt.Printf("checking Beef %s  Price %v \n", sp.website, price)
		if price <= MAX_PRICE_SHOES {
			sp.price = price
			fmt.Printf("found Beef  %s  Price %v \n", sp.website, sp.price)
			sc <- sp
		}
	}
}

func checkingChikenPrice(sp ShopAndPrice, sc chan ShopAndPrice) {
	fmt.Printf("cheching now %s \n", sp.website)
	for {
		time.Sleep(time.Second * 1)
		var price = rand.Float32() * 1000
		fmt.Printf("checking Chiken %s  Price %v \n", sp.website, price)
		if price <= MAX_PRICE_SHOES {
			sp.price = price
			fmt.Printf("found Chiken  %s  Price %v \n", sp.website, sp.price)
			sc <- sp
		}
	}
}

func sendMessage(beefChannels chan ShopAndPrice, chikenChannels chan ShopAndPrice) {
	select {
	case sp := <-chikenChannels:
		fmt.Printf("\n found a good chiken price in %v \n", sp)
	case sp := <-beefChannels:
		fmt.Printf("\n found a good beef price in %v \n", sp)
	}
}

type ShopAndPrice struct {
	website string
	price   float32
}
