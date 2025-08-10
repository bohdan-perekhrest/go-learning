// 04_data_structures.go - Go Data Structures
// Arrays, Slices, Maps, Structs, and Collections

package main

import (
    "fmt"
    "sort"
)

// STRUCT DEFINITIONS (must be outside main)

// Basic struct
type Person struct {
    Name string
    Age  int
}

// Struct with different field types
type Student struct {
    ID        int
    FirstName string
    LastName  string
    Grade     float64
    Active    bool
    Courses   []string
}

// Struct with embedded fields (composition)
type Address struct {
    Street  string
    City    string
    ZipCode string
}

type Employee struct {
    Person  // Embedded struct
    Address // Embedded struct
    ID      int
    Salary  float64
    Department string
}

// Struct with tags (used for JSON, etc.)
type Product struct {
    ID    int     `json:"id"`
    Name  string  `json:"name"`
    Price float64 `json:"price"`
}

func main() {
    // ARRAYS
    fmt.Println("=== ARRAYS ===")

    // Array declaration and initialization
    var arr1 [5]int                    // Zero-initialized array
    arr2 := [5]int{1, 2, 3, 4, 5}      // Array literal
    arr3 := [...]int{10, 20, 30}       // Compiler determines length
    arr4 := [5]int{1: 10, 3: 30}       // Specific indices

    fmt.Printf("arr1: %v\n", arr1)
    fmt.Printf("arr2: %v\n", arr2)
    fmt.Printf("arr3: %v (length: %d)\n", arr3, len(arr3))
    fmt.Printf("arr4: %v\n", arr4)

    // Array operations
    arr2[2] = 99
    fmt.Printf("Modified arr2: %v\n", arr2)
    fmt.Printf("arr2[2]: %d\n", arr2[2])
    fmt.Printf("Length of arr2: %d\n", len(arr2))

    // Multidimensional arrays
    var matrix [3][3]int
    matrix[1][1] = 5
    fmt.Printf("Matrix: %v\n", matrix)

    // Array comparison (arrays are comparable)
    arr5 := [3]int{1, 2, 3}
    arr6 := [3]int{1, 2, 3}
    fmt.Printf("arr5 == arr6: %t\n", arr5 == arr6)

    // SLICES
    fmt.Println("\n=== SLICES ===")

    // Slice creation
    var slice1 []int                          // nil slice
    slice2 := []int{1, 2, 3, 4, 5}            // slice literal
    slice3 := make([]int, 5)                   // make with length 5
    slice4 := make([]int, 3, 10)               // make with length 3, capacity 10

    fmt.Printf("slice1: %v (len: %d, cap: %d)\n", slice1, len(slice1), cap(slice1))
    fmt.Printf("slice2: %v (len: %d, cap: %d)\n", slice2, len(slice2), cap(slice2))
    fmt.Printf("slice3: %v (len: %d, cap: %d)\n", slice3, len(slice3), cap(slice3))
    fmt.Printf("slice4: %v (len: %d, cap: %d)\n", slice4, len(slice4), cap(slice4))

    // Slice from array
    sliceFromArray := arr2[1:4] // Elements at index 1, 2, 3
    fmt.Printf("Slice from array: %v\n", sliceFromArray)

    // Slice operations
    slice2 = append(slice2, 6, 7, 8)          // append elements
    fmt.Printf("After append: %v\n", slice2)

    slice2 = append(slice2, []int{9, 10}...)  // append slice
    fmt.Printf("After append slice: %v\n", slice2)

    // Slicing slices
    subSlice := slice2[2:5]
    fmt.Printf("Sub-slice [2:5]: %v\n", subSlice)

    // Copy slices
    slice5 := make([]int, len(slice2))
    copy(slice5, slice2)
    fmt.Printf("Copied slice: %v\n", slice5)

    // Remove element from slice (no built-in function)
    indexToRemove := 3
    slice2 = append(slice2[:indexToRemove], slice2[indexToRemove+1:]...)
    fmt.Printf("After removing index 3: %v\n", slice2)

    // 2D slices
    matrix2D := [][]int{
        {1, 2, 3},
        {4, 5, 6},
        {7, 8, 9},
    }
    fmt.Printf("2D slice: %v\n", matrix2D)

    // MAPS
    fmt.Println("\n=== MAPS ===")

    // Map creation
    var map1 map[string]int                    // nil map
    map2 := make(map[string]int)              // empty map
    map3 := map[string]int{                   // map literal
        "apple":  5,
        "banana": 3,
        "orange": 8,
    }

    fmt.Printf("map1: %v\n", map1)
    fmt.Printf("map2: %v\n", map2)
    fmt.Printf("map3: %v\n", map3)

    // Map operations
    map2["key1"] = 100
    map2["key2"] = 200
    fmt.Printf("map2 after adding: %v\n", map2)

    // Get value and existence check
    value, exists := map3["apple"]
    fmt.Printf("apple: %d, exists: %t\n", value, exists)

    value2, exists2 := map3["grape"]
    fmt.Printf("grape: %d, exists: %t\n", value2, exists2)

    // Delete from map
    delete(map3, "banana")
    fmt.Printf("After deleting banana: %v\n", map3)

    // Iterate over map
    fmt.Println("Iterating over map3:")
    for key, value := range map3 {
        fmt.Printf("  %s: %d\n", key, value)
    }

    // Map with complex value type
    studentGrades := map[string][]int{
        "Alice": {90, 85, 92},
        "Bob":   {78, 84, 88},
        "Carol": {95, 91, 97},
    }
    fmt.Printf("Student grades: %v\n", studentGrades)

    // STRUCTS
    fmt.Println("\n=== STRUCTS ===")

    // Struct creation
    var person1 Person
    person2 := Person{Name: "Alice", Age: 30}
    person3 := Person{"Bob", 25}  // positional

    fmt.Printf("person1: %v\n", person1)  // zero values
    fmt.Printf("person2: %v\n", person2)
    fmt.Printf("person3: %v\n", person3)

    // Accessing struct fields
    person1.Name = "Charlie"
    person1.Age = 35
    fmt.Printf("person1 after update: %v\n", person1)

    // Struct with complex fields
    student := Student{
        ID:        12345,
        FirstName: "John",
        LastName:  "Doe",
        Grade:     87.5,
        Active:    true,
        Courses:   []string{"Math", "Physics", "Chemistry"},
    }
    fmt.Printf("Student: %+v\n", student)  // %+v shows field names

    // Embedded structs
    employee := Employee{
        Person: Person{
            Name: "Jane Smith",
            Age:  28,
        },
        Address: Address{
            Street:  "123 Main St",
            City:    "New York",
            ZipCode: "10001",
        },
        ID:         1001,
        Salary:     75000.0,
        Department: "Engineering",
    }

    fmt.Printf("Employee: %+v\n", employee)

    // Access embedded fields directly
    fmt.Printf("Employee name: %s\n", employee.Name)      // from Person
    fmt.Printf("Employee city: %s\n", employee.City)      // from Address

    // Anonymous structs
    config := struct {
        Host string
        Port int
        SSL  bool
    }{
        Host: "localhost",
        Port: 8080,
        SSL:  false,
    }
    fmt.Printf("Config: %+v\n", config)

    // STRUCT METHODS (defined outside main)
    fmt.Println("\n=== STRUCT METHODS ===")

    rect := Rectangle{Width: 5, Height: 3}
    fmt.Printf("Rectangle: %+v\n", rect)
    fmt.Printf("Area: %.2f\n", rect.Area())
    fmt.Printf("Perimeter: %.2f\n", rect.Perimeter())

    rect.Scale(2)
    fmt.Printf("After scaling by 2: %+v\n", rect)
    fmt.Printf("New area: %.2f\n", rect.Area())

    // COLLECTION OPERATIONS
    fmt.Println("\n=== COLLECTION OPERATIONS ===")

    // Working with slice of structs
    people := []Person{
        {"Alice", 30},
        {"Bob", 25},
        {"Charlie", 35},
        {"Diana", 28},
    }

    fmt.Println("People:")
    for i, person := range people {
        fmt.Printf("  %d: %s (%d years old)\n", i, person.Name, person.Age)
    }

    // Sort slice of structs
    sort.Slice(people, func(i, j int) bool {
        return people[i].Age < people[j].Age
    })

    fmt.Println("People sorted by age:")
    for _, person := range people {
        fmt.Printf("  %s (%d years old)\n", person.Name, person.Age)
    }

    // Filter slice
    adults := filterAdults(people, 30)
    fmt.Printf("Adults (30+): %v\n", adults)

    // Map operation on slice
    names := extractNames(people)
    fmt.Printf("Names: %v\n", names)

    // ADVANCED EXAMPLES
    fmt.Println("\n=== ADVANCED EXAMPLES ===")

    // Slice of maps
    inventory := []map[string]interface{}{
        {"name": "Apple", "quantity": 50, "price": 1.20},
        {"name": "Banana", "quantity": 30, "price": 0.80},
        {"name": "Orange", "quantity": 25, "price": 1.50},
    }

    fmt.Println("Inventory:")
    for i, item := range inventory {
        fmt.Printf("  %d: %v\n", i, item)
    }

    // Map of slices
    categories := map[string][]string{
        "fruits":     {"apple", "banana", "orange"},
        "vegetables": {"carrot", "broccoli", "spinach"},
        "grains":     {"rice", "wheat", "oats"},
    }

    fmt.Println("Categories:")
    for category, items := range categories {
        fmt.Printf("  %s: %v\n", category, items)
    }

    // Nested maps
    users := map[string]map[string]interface{}{
        "user1": {
            "name":  "Alice",
            "email": "alice@example.com",
            "age":   30,
        },
        "user2": {
            "name":  "Bob",
            "email": "bob@example.com",
            "age":   25,
        },
    }

    fmt.Println("Users:")
    for userID, userData := range users {
        fmt.Printf("  %s: %v\n", userID, userData)
    }
}

// STRUCT METHODS (must be outside main)

type Rectangle struct {
    Width, Height float64
}

// Method with receiver
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

// Method with pointer receiver (can modify the struct)
func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor
    r.Height *= factor
}

// HELPER FUNCTIONS

func filterAdults(people []Person, minAge int) []Person {
    var adults []Person
    for _, person := range people {
        if person.Age >= minAge {
            adults = append(adults, person)
        }
    }
    return adults
}

func extractNames(people []Person) []string {
    names := make([]string, len(people))
    for i, person := range people {
        names[i] = person.Name
    }
    return names
}
