package main

import (
	"errors"
	"fmt"
	"sync"
)

type User struct {
	ID      string
	Name    string
	Balance float64
	mu      sync.Mutex
}

type Transaction struct {
	FromID string
	ToID   string
	Amount float64
}

type PaymentSystem struct {
	Users            map[string]*User
	TransactionQueue []Transaction
}

func (p *PaymentSystem) AddUser(user *User) {
	p.Users[user.ID] = user
}

func (p *PaymentSystem) AddTransaction(transaction Transaction) {
	p.TransactionQueue = append(p.TransactionQueue, transaction)
}

func (p *PaymentSystem) ProcessingTransactions(transaction Transaction) error {
	// Check Sender ID
	_, ok := p.Users[transaction.FromID]
	if !ok {
		return errors.New("Sender ID does not exist")
	}

	// Check Receiver ID
	_, ok = p.Users[transaction.ToID]
	if !ok {
		return errors.New("Receiver ID does not exist")
	}

	// Check sender balance
	err := p.Users[transaction.FromID].Withdraw(transaction.Amount)
	if err != nil {
		return err
	}

	// Top-up balance
	return p.Users[transaction.ToID].Deposit(transaction.Amount)
}

func (p *PaymentSystem) PrintBalances() {
	for _, user := range p.Users {
		fmt.Println(user.Name, user.Balance)
	}
}

func (p *PaymentSystem) Worker(ch <-chan Transaction, wg *sync.WaitGroup) {
	defer wg.Done()

	for t := range ch {
		err := p.ProcessingTransactions(t)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func (p *PaymentSystem) ProcessQueue(workerCount int) {
	ch := make(chan Transaction, len(p.TransactionQueue))
	var wg sync.WaitGroup

	// Launch workers
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go p.Worker(ch, &wg)
	}

	// Send transactions to the channel
	for _, transaction := range p.TransactionQueue {
		ch <- transaction
	}

	close(ch)
	wg.Wait()
}

func (u *User) Deposit(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}

	u.Balance += amount
	return nil
}

func (u *User) Withdraw(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if amount <= 0 {
		return errors.New("Amount must be greater than 0")
	}

	if u.Balance >= amount {
		u.Balance -= amount
		return nil
	}

	return errors.New("You have no money!")
}

func main() {
	system := NewPaymentSystem()

	user1 := NewUser("1", "Oleg", 1000)
	user2 := NewUser("2", "Aleksandr", 5000)
	user3 := NewUser("3", "Vasia", 2500)

	system.AddUser(user1)
	system.AddUser(user2)
	system.AddUser(user3)

	system.AddTransaction(NewTransaction("1", "2", 500))
	system.AddTransaction(NewTransaction("2", "3", 1000))
	system.AddTransaction(NewTransaction("3", "1", 200))

	system.ProcessQueue(3)
	system.PrintBalances()
}

func NewUser(id string, name string, balance float64) *User {
	return &User{
		ID:      id,
		Name:    name,
		Balance: balance,
	}
}

func NewPaymentSystem() *PaymentSystem {
	return &PaymentSystem{
		Users: make(map[string]*User),
	}
}

func NewTransaction(fromID, toID string, amount float64) Transaction {
	return Transaction{
		FromID: fromID,
		ToID:   toID,
		Amount: amount,
	}
}

func PrintBalances(system *PaymentSystem) {
	for _, user := range system.Users {
		fmt.Println(user.Name, user.Balance)
	}
}
