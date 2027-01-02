package main

import (
	"errors"
	"fmt"
)

type User struct {
	ID      string
	Name    string
	Balance float64
}

func (u *User) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("Amount must be greater than 0")
	}

	u.Balance += amount
	return nil
}

func (u *User) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}

	if u.Balance < amount {
		return errors.New("insufficient funds")
	}

	u.Balance -= amount
	return nil
}

func main() {
	user1 := &User{ID: "1", Name: "Oleg", Balance: 1000}
	user2 := &User{ID: "2", Name: "Aleksandr", Balance: 5000}
	user3 := &User{ID: "3", Name: "Vasia", Balance: 2500}

	if err := user1.Deposit(500); err != nil {
		fmt.Println(err)
	}
	fmt.Println(user1.Name, user1.Balance)

	if err := user2.Deposit(200); err != nil {
		fmt.Println(err)
	}
	fmt.Println(user2.Name, user2.Balance)

	if err := user1.Withdraw(300); err != nil {
		fmt.Println(err)
	}
	fmt.Println(user1.Name, user1.Balance)

	if err := user3.Withdraw(1000); err != nil {
		fmt.Println(err)
	}
	fmt.Println(user3.Name, user3.Balance)
}
