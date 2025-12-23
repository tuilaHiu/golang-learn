/* Structs + Methods + Interfaces (Intermediate)

Title: Simple Banking System (Account + Operations)

Problem:
Implement a tiny banking simulation.
You will process commands until EOF. Each command is one of:

	CREATE <id> <owner> <balance>
	DEPOSIT <id> <amount>
	WITHDRAW <id> <amount>
	TRANSFER <fromId> <toId> <amount>
	PRINT <id>

Rules:
	Account IDs are unique. Creating an existing ID should print: Error: account exists
	Withdraw/transfer must not make balance negative. If insufficient funds: Error: insufficient funds
	If account not found: Error: account not found
	PRINT outputs: <id> <owner> <balance> (balance as integer)

Requirements:
	Define type Account struct { ID, Owner string; Balance int }
	Methods:
		Deposit(amount int) error
		Withdraw(amount int) error
		Store accounts in map[string]*Account
	Parse input using bufio.Scanner or fmt.Fscan.

Example:
Input:
	CREATE A1 Alice 100
	CREATE B1 Bob 50
	TRANSFER A1 B1 30
	PRINT A1
	PRINT B1

Output:
	A1 Alice 70
	B1 Bob 80
*/
package main

import ( 
	"fmt"
	"os"
	"bufio"
	"strconv"
	"strings"
	"errors" 
)

type Account struct{
	ID string
	Owner string
	Balance int
}

func (account *Account) Deposit(amount int){
	account.Balance += amount
	fmt.Println("Done deposit for account:", account.Owner,"amount:", amount)
}
func (account *Account) Withdraw(amount int) error {
	if amount > account.Balance {
		return errors.New("Error: insufficient funds")
	}else{
		account.Balance -= amount
		fmt.Println("Done withdraw for account:", account.Owner,"amount:", amount)
		return nil
	}
}

func main(){
	accounts :=make(map[string]*Account) //Create a map to store id 
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan(){
		line:=scanner.Text()
		parts:=strings.Fields(line) //spilt string by space
		if len(parts) == 0 {
			continue
		}
		command := parts[0] //extract func name
		switch command{
		case "CREATE":
			id, owner := parts[1], parts[2]
			balance, _ :=strconv.Atoi(parts[3]) //use to transform Ascii to int

			if _, exists := accounts[id]; exists{
				fmt.Println("Error: account exists")
			}else{
				accounts[id]=&Account{ID:id, Owner: owner, Balance: balance}
			}
 		case "DEPOSIT":
			amount,_ := strconv.Atoi(parts[2])
			if acc,ok := accounts[parts[1]]; ok{
				acc.Deposit(amount)
			}else{
				fmt.Println("Error: account not found")
			}
		case "WITHDRAW":
			amount,_ := strconv.Atoi(parts[2])
			if acc,ok := accounts[parts[1]]; ok{
				acc.Withdraw(amount)
			}else{
				fmt.Println("Error: account not found")
			}
		case "TRANSFER":
			senderId, receiverId:= parts[1], parts[2]
			amount, _ := strconv.Atoi(parts[3])
			sender, okSender:= accounts[senderId]
			receiver, okReceiver:=accounts[receiverId]
			if !okSender || !okReceiver {
				fmt.Println("Error: account not found")
			}else{
				err:=sender.Withdraw(amount)
				if err==nil{
		  		receiver.Deposit(amount)
					fmt.Println("Done transfer")}
			}
		case "PRINT":
			for _, acc:=range(accounts){
				fmt.Printf("Account_id: %s, Account_owner: %s, Amount: %d\n",acc.ID, acc.Owner, acc.Balance)
			}
		}
	}
}
