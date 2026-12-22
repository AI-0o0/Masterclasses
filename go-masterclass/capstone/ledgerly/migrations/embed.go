package migrations

import (
	"embed"
	"fmt"
)

//go:embed *.up.sql
var files embed.FS

func UpSQL(version int) string {
	name := map[int]string{1: "ledgerly", 2: "worker_leases"}[version]
	if name == "" {
		panic(fmt.Sprintf("unknown migration version %d", version))
	}
	data, err := files.ReadFile(fmt.Sprintf("%06d_%s.up.sql", version, name))
	if err != nil {
		panic(err)
	}
	return string(data)
}
