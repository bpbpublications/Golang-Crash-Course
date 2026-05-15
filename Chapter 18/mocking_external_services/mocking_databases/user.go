package main

type User struct {
	ID    int
	Name  string
	Email string
}

type UserRepository interface {
	FindUser(id int) (*User, error)
}
