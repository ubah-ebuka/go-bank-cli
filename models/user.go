package models

type User struct {
	Id        int
	FirstName string
	LastName  string
	Email     string
	Phone     string
}

var users []User

func (u *User) Create() {
	u.Id = len(users) + 1
	users = append(users, *u)
}

func (u *User) Save() {}

func (u *User) GetUserByEmail(email string) User {
	var user User

	for _, val := range users {
		if val.Email == email {
			user = val
		}
	}

	return user
}
