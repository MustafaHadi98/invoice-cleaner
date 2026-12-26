package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Invoice struct {
	ID          string `json:"id"`
	Client      string `json:"client"`
	AmountCents int    `json:"amount_cents"`
	Paid        bool   `json:"paid"`
}

func main() {

	data, err := os.ReadFile("invoices.json")
	if err != nil {
		fmt.Println("cant read it", err)
		return
	}
	var inv []Invoice
	err = json.Unmarshal(data, &inv)
	if err != nil {
		fmt.Println("Invalid json file ", err)
		return
	}
	for i := range inv {
		inv[i].ID = strings.TrimSpace(inv[i].ID)
		inv[i].Client = strings.TrimSpace(inv[i].Client)
	}
	out, err := json.MarshalIndent(inv, "", " ")
	if err != nil {
		fmt.Println("Failed tarteb", err)
		return
	}
	err = os.WriteFile("cleaned_invoice.json", out, 0644)
	if err != nil {
		fmt.Println("save is failed", err)
		return
	}
	fmt.Println("Done")

}
