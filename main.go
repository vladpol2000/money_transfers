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

func (u *User) Deposit(amount float64) {
	if amount <= 0 {
		fmt.Println("Сумма пополнения должна быть больше 0")
		return
	}
	u.Balance += amount
}

func (u *User) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("сумма снятия должна быть больше 0")
	}

	if u.Balance < amount {
		return errors.New("недостаточно средств на балансе")
	}

	u.Balance -= amount
	return nil
}

func main() {
	user1 := &User{"1", "Иван", 2345}
	user2 := &User{"2", "Петя", 455000.23}
	user3 := &User{"3", "Коля", 100.00}

	fmt.Println("Начальные балансы:")
	fmt.Printf("%+v\n", *user1)
	fmt.Printf("%+v\n", *user2)
	fmt.Printf("%+v\n\n", *user3)

	user1.Deposit(300)
	fmt.Printf("user1 после Deposit: %.2f\n", user1.Balance)

	user2.Deposit(200)
	fmt.Printf("user2 после Deposit: %.2f\n", user2.Balance)

	user3.Deposit(50)
	fmt.Printf("user3 после Deposit: %.2f\n\n", user3.Balance)

	if err := user1.Withdraw(500); err != nil {
		fmt.Println("user1 Withdraw error:", err)
	} else {
		fmt.Printf("user1 после Withdraw: %.2f\n", user1.Balance)
	}

	if err := user2.Withdraw(1000); err != nil {
		fmt.Println("user2 Withdraw error:", err)
	} else {
		fmt.Printf("user2 после Withdraw: %.2f\n", user2.Balance)
	}

	if err := user3.Withdraw(100); err != nil {
		fmt.Println("user3 Withdraw error:", err)
	} else {
		fmt.Printf("user3 после Withdraw: %.2f\n", user3.Balance)
	}

	fmt.Println("\nФинальные балансы:")
	fmt.Printf("%+v\n", *user1)
	fmt.Printf("%+v\n", *user2)
	fmt.Printf("%+v\n", *user3)
}
