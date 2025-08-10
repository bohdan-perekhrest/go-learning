// 01_basics.go - Go Language Basics
// Variables, Data Types, and Constants

package main

import "fmt"

func main() {
    // VARIABLES
    // Go has several ways to declare variables

    // 1. var keyword with explicit type
    var name string = "John"
    var age int = 30
    var height float64 = 5.9
    var isStudent bool = true

    // 2. var keyword with type inference
    var city = "New York"    // string inferred
    var population = 8000000 // int inferred

    // 3. Short variable declaration (only inside functions)
    country := "USA"
    zipCode := 10001

    // 4. Multiple variable declaration
    var (
        firstName = "Alice"
        lastName  = "Smith"
        score     = 95.5
    )

    // 5. Multiple assignment
    x, y := 10, 20
    a, b, c := "hello", 42, true

    // BASIC DATA TYPES

    // Numeric types
    var int8Val int8 = 127           // -128 to 127
    var int16Val int16 = 32767       // -32768 to 32767
    var int32Val int32 = 2147483647  // -2^31 to 2^31-1
    var int64Val int64 = 9223372036854775807 // -2^63 to 2^63-1
    
    var uint8Val uint8 = 255         // 0 to 255
    var uint16Val uint16 = 65535     // 0 to 65535
    var uint32Val uint32 = 4294967295 // 0 to 2^32-1
    var uint64Val uint64 = 18446744073709551615 // 0 to 2^64-1

    // Platform dependent sizes
    var intVal int = 42        // 32 or 64 bits
    var uintVal uint = 42      // 32 or 64 bits
    var uintptrVal uintptr     // holds pointer address

    // Floating point
    var float32Val float32 = 3.14
    var float64Val float64 = 3.141592653589793

    // Complex numbers
    var complex64Val complex64 = 1 + 2i
    var complex128Val complex128 = 1 + 2i

    // Boolean
    var boolTrue bool = true
    var boolFalse bool = false

    // String
    var str1 string = "Hello, World!"
    var str2 string = `Multi-line
    string using
    backticks`

    // Byte (alias for uint8)
    var byteVal byte = 'A' // ASCII value 65

    // Rune (alias for int32) - represents Unicode code points
    var runeVal rune = '世' // Unicode character

    // ZERO VALUES
    // Variables declared without initial value get zero value
    var zeroInt int          // 0
    var zeroFloat float64    // 0.0
    var zeroBool bool        // false
    var zeroString string    // ""
    var zeroPtr *int         // nil

    // CONSTANTS
    // Constants are declared with const keyword
    const pi float64 = 3.14159
    const greeting string = "Hello"
    const maxUsers = 100 // type inferred

    // Multiple constants
    const (
        statusActive   = 1
        statusInactive = 0
        statusPending  = -1
    )

    // Iota - constant generator
    const (
        Sunday = iota    // 0
        Monday           // 1
        Tuesday          // 2
        Wednesday        // 3
        Thursday         // 4
        Friday           // 5
        Saturday         // 6
    )

    // Advanced iota usage
    const (
        _  = iota             // skip 0
        KB = 1 << (10 * iota) // 1024
        MB                    // 1048576
        GB                    // 1073741824
    )

    // TYPE CONVERSION
    var i int = 42
    var f float64 = float64(i) // explicit conversion required
    var u uint = uint(f)

    // String conversions
    var num int = 65
    var char string = string(num) // "A"

    // Print examples
    fmt.Println("=== VARIABLES ===")
    fmt.Printf("Name: %s, Age: %d\n", name, age)
    fmt.Printf("Height: %.1f, Student: %t\n", height, isStudent)
    fmt.Printf("City: %s, Population: %d\n", city, population)
    fmt.Printf("Country: %s, ZIP: %d\n", country, zipCode)
    fmt.Printf("Full name: %s %s, Score: %.1f\n", firstName, lastName, score)
    fmt.Printf("Coordinates: x=%d, y=%d\n", x, y)
    fmt.Printf("Mixed: %s, %d, %t\n", a, b, c)

    fmt.Println("\n=== DATA TYPES ===")
    fmt.Printf("int8: %d, int16: %d, int32: %d, int64: %d\n", 
               int8Val, int16Val, int32Val, int64Val)
    fmt.Printf("uint8: %d, uint16: %d, uint32: %d, uint64: %d\n", 
               uint8Val, uint16Val, uint32Val, uint64Val)
    fmt.Printf("int: %d, uint: %d, uintptr: %d\n", 
               intVal, uintVal, uintptrVal)
    fmt.Printf("float32: %f, float64: %f\n", float32Val, float64Val)
    fmt.Printf("complex64: %v, complex128: %v\n", complex64Val, complex128Val)
    fmt.Printf("bool: %t, %t\n", boolTrue, boolFalse)
    fmt.Printf("string: %s\n", str1)
    fmt.Printf("multiline: %s\n", str2)
    fmt.Printf("byte: %c (%d)\n", byteVal, byteVal)
    fmt.Printf("rune: %c (%d)\n", runeVal, runeVal)

    fmt.Println("\n=== ZERO VALUES ===")
    fmt.Printf("Zero int: %d\n", zeroInt)
    fmt.Printf("Zero float: %f\n", zeroFloat)
    fmt.Printf("Zero bool: %t\n", zeroBool)
    fmt.Printf("Zero string: '%s'\n", zeroString)
    fmt.Printf("Zero pointer: %v\n", zeroPtr)

    fmt.Println("\n=== CONSTANTS ===")
    fmt.Printf("Pi: %f\n", pi)
    fmt.Printf("Greeting: %s\n", greeting)
    fmt.Printf("Max users: %d\n", maxUsers)
    fmt.Printf("Status: Active=%d, Inactive=%d, Pending=%d\n", 
               statusActive, statusInactive, statusPending)
    fmt.Printf("Days: Sunday=%d, Monday=%d, Saturday=%d\n", 
               Sunday, Monday, Saturday)
    fmt.Printf("Bytes: KB=%d, MB=%d, GB=%d\n", KB, MB, GB)

    fmt.Println("\n=== TYPE CONVERSION ===")
    fmt.Printf("int %d -> float64 %f -> uint %d\n", i, f, u)
    fmt.Printf("int %d -> string %s\n", num, char)
}