package main

import "fmt"

type Note struct{ ID, Body string }
type NoteRepository interface{ Save(Note) error }
type Service struct{ repository NoteRepository }

func NewService(repository NoteRepository) *Service { return &Service{repository: repository} }

type memoryRepository struct{ notes []Note }

func (r *memoryRepository) Save(note Note) error { r.notes = append(r.notes, note); return nil }
func main() {
	repository := &memoryRepository{}
	_ = NewService(repository)
	fmt.Printf("repository_injected=%t\n", repository != nil)
}
