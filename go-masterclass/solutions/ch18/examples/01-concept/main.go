package main

import "fmt"

func renderAccount(id string, cents int64) string {
	return fmt.Sprintf("%s:%d.%02d", id, cents/100, cents%100)
}
func main() { fmt.Println(renderAccount("account-2048", 123456)) }
