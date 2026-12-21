package main

import "fmt"

type AuditStamp struct {
	Reference string
}

func (stamp AuditStamp) AuditLabel() string {
	return "audit:" + stamp.Reference
}

type CardAttempt struct {
	AuditStamp
	LastFour string
}

func (attempt CardAttempt) Summary() string {
	return fmt.Sprintf("%s card ending %s", attempt.AuditLabel(), attempt.LastFour)
}

func main() {
	attempt := CardAttempt{AuditStamp: AuditStamp{Reference: "PAY-81"}, LastFour: "4242"}
	fmt.Println(attempt.Reference)
	fmt.Println(attempt.Summary())
}
