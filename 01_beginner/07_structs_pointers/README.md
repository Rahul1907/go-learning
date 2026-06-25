# Module 07: Structs & Pointers 🎯

Go structs represent collections of fields, similar to classes in other languages (but without inheritance). Go pointers let you pass references to values and mutate data in place.

## Concepts

### 1. Pointers
A pointer holds the memory address of a value.
- **Address-of Operator `&`**: Generates a pointer to its operand.
- **Dereference Operator `*`**: Reads the value at the pointer's address.
- The zero value of a pointer is `nil`.
```go
var x int = 10
var p *int = &x // p is a pointer to x
fmt.Println(*p) // Prints 10 (dereferencing)
*p = 21         // Changes x to 21
```

### 2. Structs
A struct is a typed collection of fields.
```go
type Person struct {
    Name string
    Age  int
}

// Instantiation:
p1 := Person{Name: "Alice", Age: 30}
```

### 3. Pointers to Structs
You can access struct fields through a pointer. Unlike C/C++, you don't use a different arrow operator `->`; Go automatically handles dereferencing:
```go
p2 := &Person{Name: "Bob", Age: 25}
fmt.Println(p2.Name) // Equivalent to (*p2).Name; prints "Bob"
```

### 4. Mutating Values in Functions
Go is "pass by value". If you pass a struct to a function, it gets copied. If you want a function to modify the fields of a struct, you **must** pass a pointer to that struct:
```go
func Birthday(p *Person) {
    p.Age++ // Modifies the original person
}
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/01_beginner/07_structs_pointers/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Define a `BankAccount` struct with fields `Owner` (string) and `Balance` (float64).
   - Implement `NewBankAccount(owner string, initialBalance float64) *BankAccount` to return a pointer to a new `BankAccount`.
   - Implement `Deposit(account *BankAccount, amount float64)` to add `amount` to the account's balance.
   - Implement `Withdraw(account *BankAccount, amount float64) error` to deduct `amount` from the balance. If there are insufficient funds, return `errors.New("insufficient funds")` without modifying the balance.
3. Run the unit tests:
   ```bash
   go test -v
   ```
