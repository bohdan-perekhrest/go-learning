// 03_functions.go - Go Functions
// Function declaration, parameters, return values, and advanced features

package main

import (
    "fmt"
    "errors"
)

func main() {
    fmt.Println("=== BASIC FUNCTIONS ===")

    // Call basic functions
    greet()
    greetPerson("Alice")

    sum := add(5, 3)
    fmt.Printf("5 + 3 = %d\n", sum)

    quotient, remainder := divmod(17, 5)
    fmt.Printf("17 ÷ 5 = %d remainder %d\n", quotient, remainder)

    fmt.Println("\n=== NAMED RETURN VALUES ===")

    area, perimeter := rectangleCalculations(4.0, 6.0)
    fmt.Printf("Rectangle 4x6: area=%.2f, perimeter=%.2f\n", area, perimeter)

    fmt.Println("\n=== VARIADIC FUNCTIONS ===")

    fmt.Printf("Sum of no numbers: %d\n", sumNumbers())
    fmt.Printf("Sum of 1,2,3,4,5: %d\n", sumNumbers(1, 2, 3, 4, 5))

    numbers := []int{10, 20, 30}
    fmt.Printf("Sum of slice: %d\n", sumNumbers(numbers...)) // spread operator

    printInfo("John", 25, "Engineer", "New York")

    fmt.Println("\n=== FUNCTION AS VALUES ===")

    // Assign function to variable
    myAdd := add
    result := myAdd(10, 20)
    fmt.Printf("Function variable result: %d\n", result)

    // Function as parameter
    processNumbers(5, 3, add)
    processNumbers(5, 3, multiply)

    fmt.Println("\n=== ANONYMOUS FUNCTIONS ===")

    // Anonymous function
    square := func(x int) int {
        return x * x
    }
    fmt.Printf("Square of 4: %d\n", square(4))

    // Immediately invoked function
    result = func(a, b int) int {
        return a*a + b*b
    }(3, 4)
    fmt.Printf("3² + 4² = %d\n", result)

    fmt.Println("\n=== CLOSURES ===")

    counter := makeCounter()
    fmt.Printf("Counter: %d\n", counter()) // 1
    fmt.Printf("Counter: %d\n", counter()) // 2
    fmt.Printf("Counter: %d\n", counter()) // 3

    // Multiple counters
    counter1 := makeCounter()
    counter2 := makeCounter()
    fmt.Printf("Counter1: %d, Counter2: %d\n", counter1(), counter2()) // 1, 1

    fmt.Println("\n=== HIGHER ORDER FUNCTIONS ===")

    nums := []int{1, 2, 3, 4, 5}

    squared := mapInts(nums, func(x int) int { return x * x })
    fmt.Printf("Squared: %v\n", squared)

    evens := filterInts(nums, func(x int) bool { return x%2 == 0 })
    fmt.Printf("Even numbers: %v\n", evens)

    sumAll := reduceInts(nums, 0, func(acc, x int) int { return acc + x })
    fmt.Printf("Sum of all: %d\n", sumAll)

    fmt.Println("\n=== RECURSIVE FUNCTIONS ===")

    fmt.Printf("Factorial of 5: %d\n", factorial(5))
    fmt.Printf("Fibonacci of 8: %d\n", fibonacci(8))

    fmt.Println("\n=== ERROR HANDLING ===")

    result1, err := safeDivide(10, 2)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    } else {
        fmt.Printf("10 / 2 = %.2f\n", result1)
    }

    result2, err := safeDivide(10, 0)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    } else {
        fmt.Printf("10 / 0 = %.2f\n", result2)
    }

    fmt.Println("\n=== DEFER IN FUNCTIONS ===")

    deferExample()

    fmt.Println("\n=== PANIC AND RECOVER ===")

    fmt.Println("Testing panic recovery:")
    panicExample()
    fmt.Println("Program continued after panic recovery")

    fmt.Println("\n=== METHOD VALUES AND EXPRESSIONS ===")

    calc := Calculator{value: 10}

    // Method value
    addMethod := calc.Add
    calc = addMethod(5) // calc.value becomes 15
    fmt.Printf("After adding 5: %d\n", calc.value)

    // Method expression
    multiplyMethod := Calculator.Multiply
    calc = multiplyMethod(calc, 2) // calc.value becomes 30
    fmt.Printf("After multiplying by 2: %d\n", calc.value)
}

// BASIC FUNCTION DECLARATIONS

// Function with no parameters and no return value
func greet() {
    fmt.Println("Hello, World!")
}

// Function with parameter
func greetPerson(name string) {
    fmt.Printf("Hello, %s!\n", name)
}

// Function with parameters and return value
func add(a, b int) int {
    return a + b
}

// Function with same type parameters (shorthand)
func multiply(x, y int) int {
    return x * y
}

// Function with multiple return values
func divmod(dividend, divisor int) (int, int) {
    quotient := dividend / divisor
    remainder := dividend % divisor
    return quotient, remainder
}

// Function with named return values
func rectangleCalculations(length, width float64) (area, perimeter float64) {
    area = length * width
    perimeter = 2 * (length + width)
    return // naked return - returns named values
}

// VARIADIC FUNCTIONS

// Variadic function - accepts variable number of arguments
func sumNumbers(numbers ...int) int {
    total := 0
    for _, num := range numbers {
        total += num
    }
    return total
}

// Variadic with mixed parameters
func printInfo(name string, age int, details ...string) {
    fmt.Printf("Name: %s, Age: %d\n", name, age)
    for i, detail := range details {
        fmt.Printf("  Detail %d: %s\n", i+1, detail)
    }
}

// FUNCTION AS PARAMETER

func processNumbers(a, b int, operation func(int, int) int) {
    result := operation(a, b)
    fmt.Printf("Operation result: %d\n", result)
}

// CLOSURES

// Function that returns a function (closure)
func makeCounter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

// HIGHER ORDER FUNCTIONS

// Map function for integers
func mapInts(slice []int, mapper func(int) int) []int {
    result := make([]int, len(slice))
    for i, v := range slice {
        result[i] = mapper(v)
    }
    return result
}

// Filter function for integers
func filterInts(slice []int, predicate func(int) bool) []int {
    var result []int
    for _, v := range slice {
        if predicate(v) {
            result = append(result, v)
        }
    }
    return result
}

// Reduce function for integers
func reduceInts(slice []int, initial int, reducer func(int, int) int) int {
    result := initial
    for _, v := range slice {
        result = reducer(result, v)
    }
    return result
}

// RECURSIVE FUNCTIONS

// Recursive factorial
func factorial(n int) int {
    if n <= 1 {
        return 1
    }
    return n * factorial(n-1)
}

// Recursive fibonacci
func fibonacci(n int) int {
    if n <= 1 {
        return n
    }
    return fibonacci(n-1) + fibonacci(n-2)
}

// ERROR HANDLING

// Function that returns error
func safeDivide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

// DEFER EXAMPLE

func deferExample() {
    fmt.Println("Function start")

    defer fmt.Println("Deferred 1") // Executes last
    defer fmt.Println("Deferred 2") // Executes second to last
    defer fmt.Println("Deferred 3") // Executes third to last

    fmt.Println("Function middle")

    // Defer with variables captures current value
    for i := 0; i < 3; i++ {
        defer fmt.Printf("Deferred loop: %d\n", i)
    }

    fmt.Println("Function end")
    // Defers execute in reverse order (LIFO)
}

// PANIC AND RECOVER

func panicExample() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Printf("Recovered from panic: %v\n", r)
        }
    }()

    fmt.Println("About to panic...")
    panic("Something went wrong!")
    fmt.Println("This will never print")
}

// METHODS (for method value/expression example)

type Calculator struct {
    value int
}

func (c Calculator) Add(x int) Calculator {
    c.value += x
    return c
}

func (c Calculator) Multiply(x int) Calculator {
    c.value *= x
    return c
}

// INIT FUNCTION

// init function runs before main
func init() {
    fmt.Println("Init function executed")
}

// ADVANCED EXAMPLES

// Function that returns multiple functions
func mathOperations() (func(int, int) int, func(int, int) int, func(int, int) int, func(float64, float64) float64) {
    add := func(a, b int) int { return a + b }
    sub := func(a, b int) int { return a - b }
    mul := func(a, b int) int { return a * b }
    div := func(a, b float64) float64 { return a / b }

    return add, sub, mul, div
}

// Generic-like behavior with interface{}
func processValue(value interface{}, processor func(interface{}) interface{}) interface{} {
    return processor(value)
}

// Function with complex signature
func complexFunction(
    name string,
    values []int,
    mapper func(int) int,
    predicate func(int) bool,
) (result []int, count int, err error) {

    if len(values) == 0 {
        return nil, 0, errors.New("empty values slice")
    }

    for _, v := range values {
        mapped := mapper(v)
        if predicate(mapped) {
            result = append(result, mapped)
            count++
        }
    }

    return result, count, nil
}
