package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/chickenzord/go-pasadena"
)

func main() {
	client := pasadena.NewClient()
	stock, err := client.GetStockByCode("BBCA")
	if err != nil {
		log.Fatalf("Error fetching stock: %v", err)
	}
	json.NewEncoder(os.Stdout).Encode(stock)

	fmt.Println(stock.LastData.Date)
}
