package main

import "fmt"

type UserService struct {
	repo UserRepository
}

func (s *UserService) GetWelcomeMessage(id int) string {
	user, err := s.repo.FindUser(id)
	if err != nil || user == nil {
		return "User not found"
	}
	return fmt.Sprintf("Welcome, %s!", user.Name)
}
