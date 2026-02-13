package models

import "fmt"

type User struct {
	ID    int
	Name  string
	Email string
}

func (u *User) UpdateEmail(newEmail string) (bool, error) {
	if newEmail == "" {
		return false, fmt.Errorf("Invalid email and false it is!")
	}
	fmt.Printf("   > Inside UpdateEmail (pointer): Changing %s to %s\n", u.Email, newEmail)
	u.Email = newEmail
	return true, nil
}

func (u *User) ResetName() (bool, error) {
	u.Name = "Deleted User"
	return true, nil
}

func (u User) Display() {
	fmt.Printf("Display: [%d] %s <%s>\n", u.ID, u.Name, u.Email)
}
