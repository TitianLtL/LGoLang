package main

import "fmt"

type gasEngine struct {
	name    string
	gallons uint8
	mpg     uint8
}

type elEngine struct {
	name  string
	kwh   uint8
	mpkwh uint8
}

type engine interface {
	mileLeft() uint8
}

func (g gasEngine) mileLeft() uint8 {
	return g.gallons * g.mpg
}

func (e elEngine) mileLeft() uint8 {
	return e.kwh * e.mpkwh
}

func canMakeIt(e engine, miles uint8) {
	if e.mileLeft() >= miles {
		fmt.Println("Yes, you can make it!")
	} else {
		fmt.Println("No, you cannot make it.")
	}
}

func main() {
	var myGEngine gasEngine
	fmt.Println(myGEngine.name)
	myGEngine = gasEngine{name: "Adam", gallons: 20, mpg: 15}
	fmt.Println(myGEngine.mileLeft())
	canMakeIt(myGEngine, 100)
	var myEEngine elEngine = elEngine{name: "Bob", kwh: 20, mpkwh: 3}
	canMakeIt(myEEngine, 10)

}
