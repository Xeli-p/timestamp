package main

import (
	"fmt"
	"os"
	"time"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {

	err := os.MkdirAll("./files", 0777)
	check(err)

	ts, err := os.OpenFile("./files/timestamp.txt", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	check(err)
	defer ts.Close()

	for {
		ts.Truncate(0)
		ts.Seek(0, 0)
		timenow := time.Now().Format(time.RFC3339)
		_, err := ts.WriteString(timenow + "\n")
		if err != nil {
			fmt.Println("Error writing timestamp:", err)
		}
		err = ts.Sync()
		check(err)

		fmt.Println("Timestamp written:", timenow)
		time.Sleep(5 * time.Second)
	}

}
