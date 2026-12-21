package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
)

func main() {
	validService := regexp.MustCompile("^[a-z][a-z0-9-]{1,30}$")
	services := map[string]int{"ledger": 3, "auth": 5, "billing": 2}
	if !maps.Equal(services, maps.Clone(services)) {
		panic("map clone changed values")
	}
	names := make([]string, 0, len(services))
	for name := range services {
		names = append(names, name)
	}
	slices.Sort(names)
	if !slices.Contains(names, "ledger") {
		panic("ledger service missing")
	}
	index := sort.SearchStrings(names, "billing")
	if index == len(names) || names[index] != "billing" {
		panic("billing service missing")
	}
	for _, name := range names {
		fmt.Println(name, services[name], validService.MatchString(name))
	}
}
