package main

import (
	"fmt"
	"time"
)

func processData(dataChan chan string) {

	for i := 1; ; i++ {
		time.Sleep(time.Duration(i) * time.Second)

		dataChan <- "sends data"
	}
}

func main() {
	dataChan := make(chan string)
	defer close(dataChan)

	go processData(dataChan)

	clock(dataChan)

}

func clock(dataChan chan string) {

	for {
		select {
		case data := <-dataChan:
			fmt.Println(data)
		case <-time.After(4 * time.Second):
			fmt.Printf("time out!!")
			return
		}
	}

}
