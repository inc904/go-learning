package profile

type User struct {
	Name string
	Role string
}

func NewUser(name string, role string) User {
	return User{
		Name: name,
		Role: role,
	}
}

func (u User) Introduce() string {
	return "I am " + u.Name + ", role: " + u.Role
}
