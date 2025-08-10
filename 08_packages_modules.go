// 08_packages_modules.go - Go Packages and Modules
// Package creation, imports, module system, and Go tooling

package main

import (
    "encoding/json"    // Standard library package
    "fmt"             // Standard library package
    "log"             // Standard library package
    "math"            // Standard library package
    "math/rand"       // Standard library sub-package
    "net/http"        // Standard library package
    "os"              // Standard library package
    "path/filepath"   // Standard library package
    "strconv"         // Standard library package
    "strings"         // Standard library package
    "time"            // Standard library package
    
    // Third-party packages (examples - these won't work without go.mod)
    // "github.com/gorilla/mux"
    // "github.com/gin-gonic/gin"
)

// PACKAGE-LEVEL VARIABLES AND CONSTANTS
var packageVariable = "I'm a package-level variable"
const packageConstant = "I'm a package-level constant"

// EXPORTED (PUBLIC) vs UNEXPORTED (PRIVATE) IDENTIFIERS
// In Go, identifiers starting with capital letters are exported (public)
// Identifiers starting with lowercase letters are unexported (private)

// Exported struct
type Person struct {
    Name string  // Exported field
    age  int     // Unexported field (private)
}

// Exported method
func (p *Person) GetAge() int {
    return p.age
}

// Exported method
func (p *Person) SetAge(age int) {
    if age >= 0 {
        p.age = age
    }
}

// unexported function (private to this package)
func privateFunction() {
    fmt.Println("This function is private to the package")
}

// Exported function
func PublicFunction() {
    fmt.Println("This function is public and can be used by other packages")
    privateFunction() // Can call private functions within the same package
}

func main() {
    fmt.Println("=== PACKAGE BASICS ===")
    
    // Using package-level variables
    fmt.Printf("Package variable: %s\n", packageVariable)
    fmt.Printf("Package constant: %s\n", packageConstant)
    
    // Using exported and unexported members
    person := Person{Name: "Alice"}
    person.SetAge(30)
    fmt.Printf("Person: %s, Age: %d\n", person.Name, person.GetAge())
    
    PublicFunction()

    // STANDARD LIBRARY PACKAGES
    fmt.Println("\n=== STANDARD LIBRARY PACKAGES ===")
    
    // strings package
    text := "Hello, World!"
    fmt.Printf("Original: %s\n", text)
    fmt.Printf("Upper: %s\n", strings.ToUpper(text))
    fmt.Printf("Contains 'World': %t\n", strings.Contains(text, "World"))
    fmt.Printf("Split by comma: %v\n", strings.Split(text, ","))
    
    // strconv package
    numberStr := "123"
    number, err := strconv.Atoi(numberStr)
    if err != nil {
        log.Printf("Error converting string to int: %v", err)
    } else {
        fmt.Printf("String '%s' as int: %d\n", numberStr, number)
    }
    
    floatStr := "3.14159"
    floatNum, err := strconv.ParseFloat(floatStr, 64)
    if err != nil {
        log.Printf("Error converting string to float: %v", err)
    } else {
        fmt.Printf("String '%s' as float: %.2f\n", floatStr, floatNum)
    }
    
    // math package
    fmt.Printf("Square root of 16: %.2f\n", math.Sqrt(16))
    fmt.Printf("Pi: %.6f\n", math.Pi)
    fmt.Printf("Max of 10 and 20: %.0f\n", math.Max(10, 20))
    
    // time package
    now := time.Now()
    fmt.Printf("Current time: %s\n", now.Format("2006-01-02 15:04:05"))
    
    // Duration
    duration := 2 * time.Hour + 30 * time.Minute
    fmt.Printf("Duration: %s\n", duration)
    
    // Sleep for a short time
    fmt.Println("Sleeping for 1 second...")
    time.Sleep(1 * time.Second)
    fmt.Println("Done sleeping!")

    // JSON MARSHALING/UNMARSHALING
    fmt.Println("\n=== JSON PACKAGE ===")
    
    type User struct {
        ID       int      `json:"id"`
        Name     string   `json:"name"`
        Email    string   `json:"email"`
        Tags     []string `json:"tags"`
        Active   bool     `json:"active"`
        Metadata *struct {
            LastLogin time.Time `json:"last_login"`
            LoginCount int       `json:"login_count"`
        } `json:"metadata,omitempty"`
    }
    
    user := User{
        ID:     1,
        Name:   "John Doe",
        Email:  "john@example.com",
        Tags:   []string{"admin", "user"},
        Active: true,
    }
    
    // Marshal to JSON
    jsonData, err := json.Marshal(user)
    if err != nil {
        log.Printf("Error marshaling to JSON: %v", err)
    } else {
        fmt.Printf("JSON: %s\n", jsonData)
    }
    
    // Unmarshal from JSON
    jsonString := `{"id":2,"name":"Jane Smith","email":"jane@example.com","tags":["user"],"active":false}`
    var user2 User
    err = json.Unmarshal([]byte(jsonString), &user2)
    if err != nil {
        log.Printf("Error unmarshaling JSON: %v", err)
    } else {
        fmt.Printf("Unmarshaled user: %+v\n", user2)
    }

    // FILE OPERATIONS
    fmt.Println("\n=== FILE OPERATIONS ===")
    
    // Create a temporary file
    filename := "temp_example.txt"
    content := "Hello, this is a test file!\nLine 2\nLine 3"
    
    // Write to file
    err = os.WriteFile(filename, []byte(content), 0644)
    if err != nil {
        log.Printf("Error writing file: %v", err)
    } else {
        fmt.Printf("Successfully wrote to %s\n", filename)
    }
    
    // Read from file
    data, err := os.ReadFile(filename)
    if err != nil {
        log.Printf("Error reading file: %v", err)
    } else {
        fmt.Printf("File contents:\n%s\n", data)
    }
    
    // File info
    info, err := os.Stat(filename)
    if err != nil {
        log.Printf("Error getting file info: %v", err)
    } else {
        fmt.Printf("File size: %d bytes\n", info.Size())
        fmt.Printf("Modified: %s\n", info.ModTime().Format("2006-01-02 15:04:05"))
    }
    
    // Clean up
    err = os.Remove(filename)
    if err != nil {
        log.Printf("Error removing file: %v", err)
    } else {
        fmt.Printf("Successfully removed %s\n", filename)
    }
    
    // Path operations
    path := "/home/user/documents/file.txt"
    fmt.Printf("Directory: %s\n", filepath.Dir(path))
    fmt.Printf("Filename: %s\n", filepath.Base(path))
    fmt.Printf("Extension: %s\n", filepath.Ext(path))

    // RANDOM NUMBERS
    fmt.Println("\n=== RANDOM NUMBERS ===")
    
    // Seed the random number generator
    rand.Seed(time.Now().UnixNano())
    
    fmt.Printf("Random int: %d\n", rand.Int())
    fmt.Printf("Random int between 1-100: %d\n", rand.Intn(100)+1)
    fmt.Printf("Random float64: %.6f\n", rand.Float64())
    
    // Random choice from slice
    colors := []string{"red", "green", "blue", "yellow", "orange"}
    randomColor := colors[rand.Intn(len(colors))]
    fmt.Printf("Random color: %s\n", randomColor)

    // HTTP CLIENT (BASIC EXAMPLE)
    fmt.Println("\n=== HTTP CLIENT BASICS ===")
    
    // Create a simple HTTP server handler
    http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Hello, %s!", r.URL.Query().Get("name"))
    })
    
    http.HandleFunc("/json", func(w http.ResponseWriter, r *http.Request) {
        response := map[string]interface{}{
            "message": "Hello from JSON endpoint",
            "time":    time.Now(),
            "method":  r.Method,
        }
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(response)
    })
    
    fmt.Println("HTTP server examples defined (would need to run server to test)")

    // PACKAGE INITIALIZATION
    fmt.Println("\n=== PACKAGE INITIALIZATION ===")
    
    fmt.Println("Main function executing")
    demonstrateInit()

    // ALIAS IMPORTS EXAMPLE
    fmt.Println("\n=== IMPORT ALIASES ===")
    
    // You can create aliases for packages
    // import f "fmt"  // Now you can use f.Println instead of fmt.Println
    // import . "fmt"  // Import all exported names into current namespace (not recommended)
    // import _ "package" // Import for side effects only (runs init functions)

    // PACKAGE ORGANIZATION EXAMPLE
    fmt.Println("\n=== PACKAGE ORGANIZATION PRINCIPLES ===")
    
    fmt.Println(`
Package Organization Best Practices:

1. Package Names:
   - Use short, concise names
   - Use lowercase letters only
   - Avoid underscore or camelCase
   - Examples: fmt, http, json, strings

2. Directory Structure:
   myproject/
   ├── cmd/
   │   └── myapp/
   │       └── main.go
   ├── internal/
   │   ├── auth/
   │   └── database/
   ├── pkg/
   │   └── api/
   ├── go.mod
   └── go.sum

3. Import Paths:
   - Standard library first
   - Third-party packages next  
   - Local packages last
   - Separate groups with blank lines

4. Exported vs Unexported:
   - Export only what's necessary
   - Use interfaces for public APIs
   - Keep implementation details private
`)

    // MODULE SYSTEM BASICS
    fmt.Println("\n=== GO MODULES BASICS ===")
    
    fmt.Println(`
Go Modules Commands:

1. Initialize a module:
   go mod init example.com/mymodule

2. Add dependencies:
   go get github.com/gorilla/mux
   go get github.com/gin-gonic/gin@v1.7.0

3. Update dependencies:
   go get -u
   go get -u ./...

4. Remove unused dependencies:
   go mod tidy

5. Vendor dependencies:
   go mod vendor

6. Check module info:
   go list -m all
   go mod graph

Example go.mod file:
module example.com/myapp

go 1.19

require (
    github.com/gorilla/mux v1.8.0
    github.com/gin-gonic/gin v1.7.7
)

require (
    github.com/gin-contrib/sse v0.1.0 // indirect
    github.com/golang/protobuf v1.3.3 // indirect
    // ... other indirect dependencies
)
`)

    // BUILD TAGS AND CONDITIONAL COMPILATION
    fmt.Println("\n=== BUILD TAGS ===")
    
    fmt.Println(`
Build Tags Examples:

1. Platform-specific files:
   file_linux.go
   file_windows.go
   file_darwin.go

2. Build tag comments:
   //go:build linux
   //go:build windows && amd64
   //go:build !cgo

3. Using build tags:
   go build -tags=debug
   go build -tags="integration,slow"
`)

    fmt.Println("\n=== PACKAGE DOCUMENTATION ===")
    
    fmt.Println(`
Documentation Best Practices:

1. Package comment:
   // Package math provides basic mathematical functions.
   package math

2. Function documentation:
   // Sqrt returns the square root of x.
   func Sqrt(x float64) float64

3. Generate documentation:
   go doc package
   go doc package.Function
   godoc -http=:6060

4. Example functions:
   func ExampleFunction() {
       // Example code here
       // Output:
       // Expected output
   }
`)

    fmt.Println("\n=== GO TOOLING ===")
    
    fmt.Println(`
Useful Go Tools:

1. go run      - Compile and run Go programs
2. go build    - Compile packages and dependencies
3. go install  - Compile and install packages and dependencies
4. go test     - Test packages
5. go fmt      - Format Go source code
6. go vet      - Report likely mistakes in packages
7. go mod      - Module maintenance
8. go get      - Download and install packages and dependencies
9. go clean    - Remove object files and cached files
10. go version - Print Go version
11. go env     - Print Go environment information

Static Analysis Tools:
1. golint      - Lint Go source code
2. goimports   - Update Go import lines
3. golangci-lint - Fast Go linters runner
4. go-critic   - Go source code linter
`)

    fmt.Println("\n=== TESTING BASICS ===")
    
    fmt.Println(`
Testing File Example (math_test.go):

package math

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    if result != 5 {
        t.Errorf("Add(2, 3) = %d; want 5", result)
    }
}

func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(2, 3)
    }
}

func ExampleAdd() {
    result := Add(2, 3)
    fmt.Println(result)
    // Output: 5
}

Running Tests:
go test
go test -v
go test -bench=.
go test -cover
`)
}

// INIT FUNCTION DEMONSTRATION
var initValue string

func init() {
    initValue = "Initialized in init function"
    fmt.Println("init() function called")
}

func demonstrateInit() {
    fmt.Printf("Init value: %s\n", initValue)
}

// EXAMPLE OF PACKAGE-LEVEL FUNCTIONS

// Calculator represents a simple calculator
type Calculator struct {
    result float64
}

// NewCalculator creates a new calculator instance
func NewCalculator() *Calculator {
    return &Calculator{result: 0}
}

// Add adds a number to the current result
func (c *Calculator) Add(n float64) *Calculator {
    c.result += n
    return c
}

// Subtract subtracts a number from the current result  
func (c *Calculator) Subtract(n float64) *Calculator {
    c.result -= n
    return c
}

// Multiply multiplies the current result by a number
func (c *Calculator) Multiply(n float64) *Calculator {
    c.result *= n
    return c
}

// Divide divides the current result by a number
func (c *Calculator) Divide(n float64) *Calculator {
    if n != 0 {
        c.result /= n
    }
    return c
}

// Result returns the current result
func (c *Calculator) Result() float64 {
    return c.result
}

// Reset resets the calculator to zero
func (c *Calculator) Reset() *Calculator {
    c.result = 0
    return c
}

// UTILITY FUNCTIONS

// IsEven checks if a number is even
func IsEven(n int) bool {
    return n%2 == 0
}

// IsOdd checks if a number is odd
func IsOdd(n int) bool {
    return n%2 != 0
}

// Max returns the maximum of two integers
func Max(a, b int) int {
    if a > b {
        return a
    }
    return b
}

// Min returns the minimum of two integers
func Min(a, b int) int {
    if a < b {
        return a
    }
    return b
}