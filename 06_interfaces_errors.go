// 06_interfaces_errors.go - Go Interfaces and Error Handling
// Interface definitions, implementations, error types, and error handling patterns

package main

import (
    "errors"
    "fmt"
    "io"
    "math"
    "strconv"
    "strings"
)

// BASIC INTERFACES

// Simple interface
type Speaker interface {
    Speak() string
}

// Interface with multiple methods
type Shape interface {
    Area() float64
    Perimeter() float64
}

// Interface composition
type ReadWriter interface {
    io.Reader
    io.Writer
}

// Empty interface (can hold any type)
type Any interface{}

// STRUCT IMPLEMENTATIONS

type Dog struct {
    Name string
    Breed string
}

type Cat struct {
    Name string
    Color string
}

type Rectangle struct {
    Width, Height float64
}

type Circle struct {
    Radius float64
}

// CUSTOM ERROR TYPES

// Simple error type
type ValidationError struct {
    Field   string
    Message string
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("validation error in field '%s': %s", e.Field, e.Message)
}

// Error with additional context
type NetworkError struct {
    Operation string
    URL       string
    Err       error
}

func (e NetworkError) Error() string {
    return fmt.Sprintf("network error during %s to %s: %v", e.Operation, e.URL, e.Err)
}

func (e NetworkError) Unwrap() error {
    return e.Err
}

// Error with multiple possible states
type DatabaseError struct {
    Query string
    Code  int
}

func (e DatabaseError) Error() string {
    switch e.Code {
    case 1001:
        return fmt.Sprintf("connection failed: %s", e.Query)
    case 1002:
        return fmt.Sprintf("syntax error in query: %s", e.Query)
    case 1003:
        return fmt.Sprintf("permission denied: %s", e.Query)
    default:
        return fmt.Sprintf("database error %d: %s", e.Code, e.Query)
    }
}

func main() {
    // BASIC INTERFACE USAGE
    fmt.Println("=== BASIC INTERFACES ===")
    
    dog := Dog{Name: "Buddy", Breed: "Golden Retriever"}
    cat := Cat{Name: "Whiskers", Color: "Orange"}
    
    // Both implement Speaker interface
    speakers := []Speaker{dog, cat}
    
    for _, speaker := range speakers {
        fmt.Printf("Animal says: %s\n", speaker.Speak())
    }
    
    // Type assertions
    for _, speaker := range speakers {
        switch animal := speaker.(type) {
        case Dog:
            fmt.Printf("Dog breed: %s\n", animal.Breed)
        case Cat:
            fmt.Printf("Cat color: %s\n", animal.Color)
        }
    }

    // INTERFACE WITH MULTIPLE METHODS
    fmt.Println("\n=== SHAPE INTERFACE ===")
    
    rect := Rectangle{Width: 5, Height: 3}
    circle := Circle{Radius: 4}
    
    shapes := []Shape{rect, circle}
    
    for i, shape := range shapes {
        fmt.Printf("Shape %d:\n", i+1)
        fmt.Printf("  Area: %.2f\n", shape.Area())
        fmt.Printf("  Perimeter: %.2f\n", shape.Perimeter())
        
        // Type-specific operations
        if r, ok := shape.(Rectangle); ok {
            fmt.Printf("  Rectangle dimensions: %.1f x %.1f\n", r.Width, r.Height)
        }
        if c, ok := shape.(Circle); ok {
            fmt.Printf("  Circle radius: %.1f\n", c.Radius)
        }
    }

    // EMPTY INTERFACE
    fmt.Println("\n=== EMPTY INTERFACE ===")
    
    // interface{} can hold any type
    var anything interface{}
    
    anything = 42
    fmt.Printf("anything = %v (type: %T)\n", anything, anything)
    
    anything = "hello"
    fmt.Printf("anything = %v (type: %T)\n", anything, anything)
    
    anything = []int{1, 2, 3}
    fmt.Printf("anything = %v (type: %T)\n", anything, anything)
    
    // Type assertion with empty interface
    value := anything.([]int)
    fmt.Printf("Type asserted slice: %v\n", value)
    
    // Safe type assertion
    if str, ok := anything.(string); ok {
        fmt.Printf("It's a string: %s\n", str)
    } else {
        fmt.Println("It's not a string")
    }

    // INTERFACE VALUES AND NIL
    fmt.Println("\n=== INTERFACE VALUES AND NIL ===")
    
    var speaker Speaker
    fmt.Printf("nil interface: %v\n", speaker)
    fmt.Printf("speaker == nil: %t\n", speaker == nil)
    
    var dogPtr *Dog
    speaker = dogPtr // interface holds nil pointer
    fmt.Printf("interface with nil pointer: %v\n", speaker)
    fmt.Printf("speaker == nil: %t\n", speaker == nil) // false! interface is not nil
    
    if speaker != nil {
        // This would panic because dogPtr is nil
        // fmt.Println(speaker.Speak())
        fmt.Println("Interface is not nil, but pointer inside is nil")
    }

    // BASIC ERROR HANDLING
    fmt.Println("\n=== BASIC ERROR HANDLING ===")
    
    // Function that returns error
    result, err := divide(10, 2)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    } else {
        fmt.Printf("10 / 2 = %.2f\n", result)
    }
    
    result, err = divide(10, 0)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    } else {
        fmt.Printf("10 / 0 = %.2f\n", result)
    }

    // CUSTOM ERROR TYPES
    fmt.Println("\n=== CUSTOM ERROR TYPES ===")
    
    err = validateUser("", "test@example.com")
    if err != nil {
        fmt.Printf("Validation error: %v\n", err)
        
        // Type assertion to get specific error type
        if ve, ok := err.(ValidationError); ok {
            fmt.Printf("Error field: %s\n", ve.Field)
        }
    }
    
    err = validateUser("john", "invalid-email")
    if err != nil {
        fmt.Printf("Validation error: %v\n", err)
    }

    // ERROR WRAPPING AND UNWRAPPING
    fmt.Println("\n=== ERROR WRAPPING ===")
    
    err = performNetworkOperation()
    if err != nil {
        fmt.Printf("Network operation failed: %v\n", err)
        
        // Unwrap error
        if ne, ok := err.(NetworkError); ok {
            fmt.Printf("Operation: %s\n", ne.Operation)
            fmt.Printf("URL: %s\n", ne.URL)
            if ne.Err != nil {
                fmt.Printf("Underlying error: %v\n", ne.Err)
            }
        }
    }

    // MULTIPLE RETURN VALUES WITH ERRORS
    fmt.Println("\n=== MULTIPLE RETURN VALUES ===")
    
    data, count, err := processData([]string{"1", "2", "abc", "4", "xyz"})
    if err != nil {
        fmt.Printf("Processing error: %v\n", err)
    }
    fmt.Printf("Processed data: %v\n", data)
    fmt.Printf("Valid items: %d\n", count)

    // ERROR HANDLING PATTERNS
    fmt.Println("\n=== ERROR HANDLING PATTERNS ===")
    
    // Pattern 1: Early return
    if err := riskyOperation1(); err != nil {
        fmt.Printf("Operation 1 failed: %v\n", err)
        return // Would return from main in real scenario
    }
    
    // Pattern 2: Error accumulation
    var errs []error
    if err := riskyOperation2(); err != nil {
        errs = append(errs, err)
    }
    if err := riskyOperation3(); err != nil {
        errs = append(errs, err)
    }
    
    if len(errs) > 0 {
        fmt.Printf("Multiple errors occurred: %v\n", errs)
    }
    
    // Pattern 3: Default values on error
    value, err := getConfigValue("timeout")
    if err != nil {
        value = "30s" // default value
        fmt.Printf("Using default value due to error: %v\n", err)
    }
    fmt.Printf("Config value: %s\n", value)

    // PANIC AND RECOVER
    fmt.Println("\n=== PANIC AND RECOVER ===")
    
    fmt.Println("Testing panic recovery:")
    safeFunction()
    fmt.Println("Program continued after panic recovery")

    // INTERFACE SATISFACTION
    fmt.Println("\n=== INTERFACE SATISFACTION ===")
    
    // io.Writer interface example
    var writer io.Writer
    var builder strings.Builder
    
    writer = &builder // strings.Builder implements io.Writer
    
    writer.Write([]byte("Hello, "))
    writer.Write([]byte("World!"))
    
    fmt.Printf("Writer output: %s\n", builder.String())

    // ADVANCED INTERFACE PATTERNS
    fmt.Println("\n=== ADVANCED PATTERNS ===")
    
    // Interface as constraint
    processShapes([]Shape{
        Rectangle{Width: 3, Height: 4},
        Circle{Radius: 2.5},
    })
    
    // Interface for testing/mocking
    service := &UserService{
        validator: &EmailValidator{},
    }
    
    user := User{Email: "test@example.com", Age: 25}
    if service.CreateUser(user) {
        fmt.Println("User created successfully")
    }
    
    user2 := User{Email: "invalid", Age: 15}
    if !service.CreateUser(user2) {
        fmt.Println("User creation failed")
    }
}

// INTERFACE IMPLEMENTATIONS

func (d Dog) Speak() string {
    return fmt.Sprintf("Woof! I'm %s, a %s", d.Name, d.Breed)
}

func (c Cat) Speak() string {
    return fmt.Sprintf("Meow! I'm %s, a %s cat", c.Name, c.Color)
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}

// ERROR-RETURNING FUNCTIONS

func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

func validateUser(name, email string) error {
    if name == "" {
        return ValidationError{
            Field:   "name",
            Message: "name cannot be empty",
        }
    }
    if !strings.Contains(email, "@") {
        return ValidationError{
            Field:   "email",
            Message: "email must contain @ symbol",
        }
    }
    return nil
}

func performNetworkOperation() error {
    // Simulate a network error
    underlying := errors.New("connection timeout")
    return NetworkError{
        Operation: "GET",
        URL:       "https://api.example.com",
        Err:       underlying,
    }
}

func processData(input []string) ([]int, int, error) {
    var result []int
    var validCount int
    
    for _, s := range input {
        if num, err := strconv.Atoi(s); err == nil {
            result = append(result, num)
            validCount++
        }
    }
    
    if validCount == 0 {
        return nil, 0, errors.New("no valid integers found")
    }
    
    return result, validCount, nil
}

// RISKY OPERATIONS FOR ERROR PATTERNS

func riskyOperation1() error {
    // Simulate random failure
    return errors.New("operation 1 failed")
}

func riskyOperation2() error {
    return errors.New("operation 2 failed")
}

func riskyOperation3() error {
    return nil // Success
}

func getConfigValue(key string) (string, error) {
    // Simulate config lookup failure
    return "", errors.New("config key not found")
}

// PANIC AND RECOVER EXAMPLE

func safeFunction() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Printf("Recovered from panic: %v\n", r)
        }
    }()
    
    dangerousFunction()
}

func dangerousFunction() {
    panic("Something went terribly wrong!")
}

// ADVANCED EXAMPLES

func processShapes(shapes []Shape) {
    var totalArea float64
    for _, shape := range shapes {
        totalArea += shape.Area()
    }
    fmt.Printf("Total area of all shapes: %.2f\n", totalArea)
}

// Interface for dependency injection/testing
type Validator interface {
    Validate(email string) bool
}

type EmailValidator struct{}

func (ev *EmailValidator) Validate(email string) bool {
    return strings.Contains(email, "@") && len(email) > 5
}

type User struct {
    Email string
    Age   int
}

type UserService struct {
    validator Validator
}

func (us *UserService) CreateUser(user User) bool {
    if user.Age < 18 {
        return false
    }
    return us.validator.Validate(user.Email)
}