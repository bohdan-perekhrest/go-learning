// 02_control_structures.go - Go Control Flow
// If/Else, Loops, Switch Statements, and Flow Control

package main

import (
    "fmt"
    "math/rand"
    "time"
)

func main() {
    // IF/ELSE STATEMENTS
    
    fmt.Println("=== IF/ELSE STATEMENTS ===")
    
    // Basic if statement
    age := 25
    if age >= 18 {
        fmt.Println("You are an adult")
    }

    // If-else
    score := 85
    if score >= 90 {
        fmt.Println("Grade: A")
    } else if score >= 80 {
        fmt.Println("Grade: B")
    } else if score >= 70 {
        fmt.Println("Grade: C")
    } else {
        fmt.Println("Grade: F")
    }

    // If with short statement
    if num := 42; num%2 == 0 {
        fmt.Printf("%d is even\n", num)
    } else {
        fmt.Printf("%d is odd\n", num)
    }
    // Note: 'num' is only accessible within the if block

    // If with function call
    if result := checkPositive(15); result {
        fmt.Println("Number is positive")
    }

    // FOR LOOPS
    // Go has only 'for' loop (no while or do-while)

    fmt.Println("\n=== FOR LOOPS ===")

    // 1. Traditional for loop (like C)
    fmt.Println("Traditional for loop:")
    for i := 0; i < 5; i++ {
        fmt.Printf("i = %d\n", i)
    }

    // 2. While-style for loop
    fmt.Println("\nWhile-style for loop:")
    j := 0
    for j < 3 {
        fmt.Printf("j = %d\n", j)
        j++
    }

    // 3. Infinite loop (use with break)
    fmt.Println("\nInfinite loop with break:")
    k := 0
    for {
        if k >= 3 {
            break
        }
        fmt.Printf("k = %d\n", k)
        k++
    }

    // 4. For with range (iterating over collections)
    fmt.Println("\nFor-range with slice:")
    numbers := []int{10, 20, 30, 40, 50}
    
    // Range with index and value
    for index, value := range numbers {
        fmt.Printf("Index: %d, Value: %d\n", index, value)
    }

    // Range with only index
    for index := range numbers {
        fmt.Printf("Index only: %d\n", index)
    }

    // Range with only value
    for _, value := range numbers {
        fmt.Printf("Value only: %d\n", value)
    }

    // Range with string
    fmt.Println("\nFor-range with string:")
    text := "Hello"
    for i, char := range text {
        fmt.Printf("Index: %d, Character: %c\n", i, char)
    }

    // Range with map
    fmt.Println("\nFor-range with map:")
    colors := map[string]string{
        "red":   "#FF0000",
        "green": "#00FF00",
        "blue":  "#0000FF",
    }
    for key, value := range colors {
        fmt.Printf("Color: %s, Hex: %s\n", key, value)
    }

    // SWITCH STATEMENTS

    fmt.Println("\n=== SWITCH STATEMENTS ===")

    // Basic switch
    day := "Wednesday"
    switch day {
    case "Monday":
        fmt.Println("Start of work week")
    case "Tuesday", "Wednesday", "Thursday": // Multiple cases
        fmt.Println("Middle of work week")
    case "Friday":
        fmt.Println("TGIF!")
    case "Saturday", "Sunday":
        fmt.Println("Weekend!")
    default:
        fmt.Println("Unknown day")
    }

    // Switch with expression
    grade := 85
    switch {
    case grade >= 90:
        fmt.Println("Excellent!")
    case grade >= 80:
        fmt.Println("Good job!")
    case grade >= 70:
        fmt.Println("Not bad")
    default:
        fmt.Println("Need improvement")
    }

    // Switch with short statement
    switch hour := time.Now().Hour(); {
    case hour < 12:
        fmt.Println("Good morning!")
    case hour < 17:
        fmt.Println("Good afternoon!")
    default:
        fmt.Println("Good evening!")
    }

    // Type switch (for interfaces)
    var value interface{} = 42
    switch v := value.(type) {
    case int:
        fmt.Printf("Integer: %d\n", v)
    case string:
        fmt.Printf("String: %s\n", v)
    case bool:
        fmt.Printf("Boolean: %t\n", v)
    default:
        fmt.Printf("Unknown type: %T\n", v)
    }

    // Switch with fallthrough
    number := 2
    switch number {
    case 1:
        fmt.Print("One ")
        fallthrough
    case 2:
        fmt.Print("Two ")
        fallthrough
    case 3:
        fmt.Print("Three ")
    }
    fmt.Println() // New line

    // FLOW CONTROL STATEMENTS

    fmt.Println("\n=== FLOW CONTROL ===")

    // Continue - skip current iteration
    fmt.Println("Numbers except 3 and 7:")
    for i := 1; i <= 10; i++ {
        if i == 3 || i == 7 {
            continue
        }
        fmt.Printf("%d ", i)
    }
    fmt.Println()

    // Break - exit loop
    fmt.Println("Numbers until 6:")
    for i := 1; i <= 10; i++ {
        if i == 6 {
            break
        }
        fmt.Printf("%d ", i)
    }
    fmt.Println()

    // Labeled break and continue
    fmt.Println("Labeled break example:")
outer:
    for i := 1; i <= 3; i++ {
        for j := 1; j <= 3; j++ {
            if i == 2 && j == 2 {
                break outer // breaks out of both loops
            }
            fmt.Printf("(%d,%d) ", i, j)
        }
    }
    fmt.Println()

    fmt.Println("Labeled continue example:")
outer2:
    for i := 1; i <= 3; i++ {
        for j := 1; j <= 3; j++ {
            if i == 2 && j == 2 {
                continue outer2 // continues outer loop
            }
            fmt.Printf("(%d,%d) ", i, j)
        }
    }
    fmt.Println()

    // DEFER STATEMENT
    fmt.Println("\n=== DEFER STATEMENT ===")
    
    // Defer executes when surrounding function returns
    defer fmt.Println("This prints last")
    fmt.Println("This prints first")
    fmt.Println("This prints second")
    
    // Multiple defers - LIFO order
    defer fmt.Println("Defer 1")
    defer fmt.Println("Defer 2")
    defer fmt.Println("Defer 3")
    
    // Defer with function call
    deferExample()

    // GOTO STATEMENT (rarely used)
    fmt.Println("\n=== GOTO STATEMENT ===")
    
    i := 0
Loop:
    if i < 3 {
        fmt.Printf("Goto loop: %d\n", i)
        i++
        goto Loop
    }

    // Random example demonstrating control flow
    fmt.Println("\n=== RANDOM EXAMPLE ===")
    rand.Seed(time.Now().UnixNano())
    
    for attempt := 1; attempt <= 5; attempt++ {
        number := rand.Intn(10) + 1
        fmt.Printf("Attempt %d: Generated %d", attempt, number)
        
        switch {
        case number == 7:
            fmt.Println(" - Lucky seven! You win!")
            break
        case number%2 == 0:
            fmt.Println(" - Even number, try again")
        case number < 5:
            fmt.Println(" - Too low, try again")
        default:
            fmt.Println(" - Odd and high, close but try again")
        }
        
        if number == 7 {
            break
        }
    }
}

// Helper function for if statement example
func checkPositive(n int) bool {
    return n > 0
}

// Function demonstrating defer
func deferExample() {
    fmt.Println("Function start")
    defer fmt.Println("Deferred in function")
    fmt.Println("Function middle")
    // "Deferred in function" will print when function returns
}