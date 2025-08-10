// 05_pointers_methods.go - Go Pointers and Methods
// Pointers, memory addresses, method receivers, and pointer operations

package main

import (
    "fmt"
    "unsafe"
)

// STRUCT DEFINITIONS FOR METHODS

type Point struct {
    X, Y float64
}

type Circle struct {
    Center Point
    Radius float64
}

type BankAccount struct {
    balance float64
    owner   string
}

type Counter struct {
    value int
}

func main() {
    // BASIC POINTERS
    fmt.Println("=== BASIC POINTERS ===")

    // Variable and its pointer
    x := 42
    ptr := &x  // & gets the address of x

    fmt.Printf("x = %d\n", x)
    fmt.Printf("Address of x: %p\n", &x)
    fmt.Printf("ptr = %p\n", ptr)
    fmt.Printf("Value pointed to by ptr: %d\n", *ptr) // * dereferences pointer

    // Modify value through pointer
    *ptr = 100
    fmt.Printf("After *ptr = 100, x = %d\n", x)

    // Zero value of pointer is nil
    var nilPtr *int
    fmt.Printf("nil pointer: %v\n", nilPtr)

    if nilPtr == nil {
        fmt.Println("nilPtr is nil")
    }

    // POINTER ARITHMETIC (limited in Go)
    fmt.Println("\n=== POINTER INFORMATION ===")

    // Pointer size
    fmt.Printf("Size of pointer: %d bytes\n", unsafe.Sizeof(ptr))

    // Multiple pointers to same variable
    ptr2 := &x
    fmt.Printf("ptr == ptr2: %t\n", ptr == ptr2)
    fmt.Printf("*ptr == *ptr2: %t\n", *ptr == *ptr2)

    // POINTERS WITH DIFFERENT TYPES
    fmt.Println("\n=== POINTERS WITH DIFFERENT TYPES ===")

    var str string = "Hello"
    var strPtr *string = &str
    fmt.Printf("String: %s, Pointer: %p, Dereferenced: %s\n", str, strPtr, *strPtr)

    var flag bool = true
    var flagPtr *bool = &flag
    fmt.Printf("Bool: %t, Pointer: %p, Dereferenced: %t\n", flag, flagPtr, *flagPtr)

    // Array pointer
    arr := [3]int{1, 2, 3}
    var arrPtr *[3]int = &arr
    fmt.Printf("Array: %v, Pointer: %p\n", arr, arrPtr)
    fmt.Printf("First element via pointer: %d\n", arrPtr[0])

    // POINTERS WITH STRUCTS
    fmt.Println("\n=== POINTERS WITH STRUCTS ===")

    person := struct {
        name string
        age  int
    }{"Alice", 30}

    personPtr := &person
    fmt.Printf("Person: %+v\n", person)
    fmt.Printf("Person pointer: %p\n", personPtr)

    // Access fields through pointer
    fmt.Printf("Name via pointer: %s\n", (*personPtr).name)
    fmt.Printf("Age via pointer: %d\n", personPtr.age) // shorthand - Go auto-dereferences

    // Modify through pointer
    personPtr.age = 31
    fmt.Printf("After modification: %+v\n", person)

    // CREATING POINTERS WITH new()
    fmt.Println("\n=== CREATING POINTERS WITH new() ===")

    // new() allocates memory and returns pointer
    intPtr := new(int)
    fmt.Printf("new(int): %p, value: %d\n", intPtr, *intPtr)

    *intPtr = 42
    fmt.Printf("After assignment: %p, value: %d\n", intPtr, *intPtr)

    // new with struct
    pointPtr := new(Point)
    fmt.Printf("new(Point): %p, value: %+v\n", pointPtr, *pointPtr)

    pointPtr.X = 10.5
    pointPtr.Y = 20.3
    fmt.Printf("After assignment: %+v\n", *pointPtr)

    // POINTERS TO SLICES, MAPS
    fmt.Println("\n=== POINTERS TO SLICES AND MAPS ===")

    // Slice
    slice := []int{1, 2, 3, 4, 5}
    slicePtr := &slice

    fmt.Printf("Slice: %v\n", slice)
    fmt.Printf("Slice pointer: %p\n", slicePtr)

    // Modify slice through pointer
    *slicePtr = append(*slicePtr, 6)
    fmt.Printf("After append: %v\n", slice)

    // Map
    m := map[string]int{"a": 1, "b": 2}
    mapPtr := &m

    fmt.Printf("Map: %v\n", m)
    (*mapPtr)["c"] = 3
    fmt.Printf("After adding key: %v\n", m)

    // FUNCTION PARAMETERS - PASS BY VALUE vs POINTER
    fmt.Println("\n=== FUNCTION PARAMETERS ===")

    value := 10
    fmt.Printf("Before functions: %d\n", value)

    passByValue(value)
    fmt.Printf("After passByValue: %d\n", value) // unchanged

    passByPointer(&value)
    fmt.Printf("After passByPointer: %d\n", value) // changed

    // METHODS WITH VALUE RECEIVERS
    fmt.Println("\n=== METHODS WITH VALUE RECEIVERS ===")

    p1 := Point{X: 3, Y: 4}
    fmt.Printf("Point: %+v\n", p1)
    fmt.Printf("Distance from origin: %.2f\n", p1.Distance())

    // Value receiver - original struct unchanged
    p1.Scale(2)
    fmt.Printf("After Scale (value receiver): %+v\n", p1) // unchanged

    // METHODS WITH POINTER RECEIVERS
    fmt.Println("\n=== METHODS WITH POINTER RECEIVERS ===")

    p2 := Point{X: 3, Y: 4}
    fmt.Printf("Point: %+v\n", p2)

    // Pointer receiver - original struct modified
    p2.ScalePtr(2)
    fmt.Printf("After ScalePtr (pointer receiver): %+v\n", p2) // changed

    // Can call pointer receiver methods on values (Go handles conversion)
    p3 := Point{X: 1, Y: 1}
    p3.ScalePtr(3) // Go converts to (&p3).ScalePtr(3)
    fmt.Printf("Point after pointer method on value: %+v\n", p3)

    // Can call value receiver methods on pointers
    p4Ptr := &Point{X: 2, Y: 2}
    distance := p4Ptr.Distance() // Go converts to (*p4Ptr).Distance()
    fmt.Printf("Distance from pointer: %.2f\n", distance)

    // METHOD SETS AND INTERFACES
    fmt.Println("\n=== METHOD SETS ===")

    // Both value and pointer can call value receiver methods
    circle1 := Circle{Center: Point{0, 0}, Radius: 5}
    circle2 := &Circle{Center: Point{0, 0}, Radius: 5}

    fmt.Printf("circle1 area: %.2f\n", circle1.Area())
    fmt.Printf("circle2 area: %.2f\n", circle2.Area())

    // Only pointer can call pointer receiver methods directly
    circle1.Resize(2)  // Go converts to (&circle1).Resize(2)
    circle2.Resize(2)  // Direct call

    fmt.Printf("After resize - circle1: %+v\n", circle1)
    fmt.Printf("After resize - circle2: %+v\n", *circle2)

    // PRACTICAL EXAMPLES
    fmt.Println("\n=== PRACTICAL EXAMPLES ===")

    // Bank account with pointer methods
    account := BankAccount{balance: 1000.0, owner: "John Doe"}
    fmt.Printf("Initial account: %+v\n", account)

    account.Deposit(500.0)
    fmt.Printf("After deposit: %+v\n", account)

    success := account.Withdraw(200.0)
    fmt.Printf("Withdrawal success: %t, Account: %+v\n", success, account)

    success = account.Withdraw(2000.0)
    fmt.Printf("Large withdrawal success: %t, Account: %+v\n", success, account)

    // Counter with both value and pointer methods
    counter := Counter{value: 0}
    fmt.Printf("Initial counter: %+v\n", counter)

    // This won't change the original (value receiver)
    newCounter := counter.IncrementValue()
    fmt.Printf("Original counter: %+v, New counter: %+v\n", counter, newCounter)

    // This will change the original (pointer receiver)
    counter.IncrementPointer()
    fmt.Printf("After pointer increment: %+v\n", counter)

    // POINTER SLICES AND ARRAYS
    fmt.Println("\n=== POINTER SLICES ===")

    numbers := []int{1, 2, 3, 4, 5}

    // Slice of pointers to integers
    var pointerSlice []*int
    for i := range numbers {
        pointerSlice = append(pointerSlice, &numbers[i])
    }

    fmt.Printf("Original numbers: %v\n", numbers)
    fmt.Print("Pointer slice values: ")
    for _, ptr := range pointerSlice {
        fmt.Printf("%d ", *ptr)
    }
    fmt.Println()

    // Modify through pointers
    for _, ptr := range pointerSlice {
        *ptr *= 2
    }
    fmt.Printf("Numbers after modification through pointers: %v\n", numbers)

    // COMMON POINTER PATTERNS
    fmt.Println("\n=== COMMON POINTER PATTERNS ===")

    // Optional fields (pointers can be nil)
    type User struct {
        Name  string
        Email *string // Optional field
        Phone *string // Optional field
    }

    user1 := User{Name: "Alice"}
    fmt.Printf("User1: %+v\n", user1)

    email := "alice@example.com"
    user2 := User{
        Name:  "Bob",
        Email: &email,
    }
    fmt.Printf("User2: %+v\n", user2)

    if user2.Email != nil {
        fmt.Printf("Bob's email: %s\n", *user2.Email)
    }

    // Helper function for creating string pointers
    stringPtr := func(s string) *string { return &s }
    user3 := User{
        Name:  "Carol",
        Email: stringPtr("carol@example.com"),
        Phone: stringPtr("555-0123"),
    }
    fmt.Printf("User3: %+v\n", user3)
}

// FUNCTIONS FOR DEMONSTRATION

func passByValue(x int) {
    x = 999 // This doesn't affect the original variable
    fmt.Printf("Inside passByValue: %d\n", x)
}

func passByPointer(x *int) {
    *x = 999 // This modifies the original variable
    fmt.Printf("Inside passByPointer: %d\n", *x)
}

// METHODS FOR Point STRUCT

// Value receiver - doesn't modify original
func (p Point) Distance() float64 {
    return p.X*p.X + p.Y*p.Y // Simplified distance calculation
}

// Value receiver - doesn't modify original
func (p Point) Scale(factor float64) Point {
    return Point{X: p.X * factor, Y: p.Y * factor}
}

// Pointer receiver - modifies original
func (p *Point) ScalePtr(factor float64) {
    p.X *= factor
    p.Y *= factor
}

// String method for better printing
func (p Point) String() string {
    return fmt.Sprintf("Point(%.2f, %.2f)", p.X, p.Y)
}

// METHODS FOR Circle STRUCT

func (c Circle) Area() float64 {
    return 3.14159 * c.Radius * c.Radius
}

func (c *Circle) Resize(factor float64) {
    c.Radius *= factor
}

// METHODS FOR BankAccount STRUCT

func (b *BankAccount) Deposit(amount float64) {
    if amount > 0 {
        b.balance += amount
    }
}

func (b *BankAccount) Withdraw(amount float64) bool {
    if amount > 0 && amount <= b.balance {
        b.balance -= amount
        return true
    }
    return false
}

func (b BankAccount) GetBalance() float64 {
    return b.balance
}

func (b BankAccount) GetOwner() string {
    return b.owner
}

// METHODS FOR Counter STRUCT

// Value receiver - returns new Counter, doesn't modify original
func (c Counter) IncrementValue() Counter {
    c.value++
    return c
}

// Pointer receiver - modifies original
func (c *Counter) IncrementPointer() {
    c.value++
}

func (c Counter) GetValue() int {
    return c.value
}
