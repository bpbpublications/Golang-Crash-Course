package main

type MockUserRepo struct {
	users map[int]*User
}

func (m *MockUserRepo) FindUser(id int) (*User, error) {
	if user, exists := m.users[id]; exists {
		return user, nil
	}
	return nil, nil
}
