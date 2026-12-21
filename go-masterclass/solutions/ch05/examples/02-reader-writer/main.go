package main

import (
	"fmt"
	"io"
	"strings"
)

type Transfer struct {
	Reference string
	Cents     int64
}

func (transfer Transfer) String() string {
	return fmt.Sprintf("transfer %s: %d cents", transfer.Reference, transfer.Cents)
}

func copyReport(destination io.Writer, source io.Reader) error {
	_, err := io.Copy(destination, source)
	return err
}

func main() {
	transfer := Transfer{Reference: "TR-204", Cents: 8500}
	var report strings.Builder
	if err := copyReport(&report, strings.NewReader(transfer.String()+"\n")); err != nil {
		fmt.Println("copy report:", err)
		return
	}
	fmt.Print(report.String())
}
