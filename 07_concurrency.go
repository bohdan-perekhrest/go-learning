// 07_concurrency.go - Go Concurrency
// Goroutines, Channels, Select, Sync primitives, and Concurrency patterns

package main

import (
    "context"
    "fmt"
    "math/rand"
    "sync"
    "time"
)

func main() {
    fmt.Println("=== BASIC GOROUTINES ===")
    
    // Basic goroutine
    go sayHello()
    
    // Goroutine with parameters
    go greetPerson("Alice")
    go greetPerson("Bob")
    
    // Anonymous goroutine
    go func() {
        fmt.Println("Anonymous goroutine executing")
    }()
    
    // Wait a bit for goroutines to execute
    time.Sleep(2 * time.Second)

    // GOROUTINES WITH WAITGROUP
    fmt.Println("\n=== GOROUTINES WITH WAITGROUP ===")
    
    var wg sync.WaitGroup
    
    for i := 1; i <= 3; i++ {
        wg.Add(1) // Increment counter
        go func(id int) {
            defer wg.Done() // Decrement counter when done
            fmt.Printf("Worker %d starting\n", id)
            time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)
            fmt.Printf("Worker %d finished\n", id)
        }(i)
    }
    
    wg.Wait() // Wait for all goroutines to finish
    fmt.Println("All workers completed")

    // BASIC CHANNELS
    fmt.Println("\n=== BASIC CHANNELS ===")
    
    // Create a channel
    ch := make(chan string)
    
    // Send data in a goroutine
    go func() {
        time.Sleep(1 * time.Second)
        ch <- "Hello from channel!"
    }()
    
    // Receive data (this blocks until data is available)
    message := <-ch
    fmt.Printf("Received: %s\n", message)

    // BUFFERED CHANNELS
    fmt.Println("\n=== BUFFERED CHANNELS ===")
    
    // Buffered channel with capacity 3
    bufferedCh := make(chan int, 3)
    
    // Send without goroutine (won't block until buffer is full)
    bufferedCh <- 1
    bufferedCh <- 2
    bufferedCh <- 3
    
    fmt.Printf("Channel length: %d, capacity: %d\n", len(bufferedCh), cap(bufferedCh))
    
    // Receive values
    fmt.Printf("Received: %d\n", <-bufferedCh)
    fmt.Printf("Received: %d\n", <-bufferedCh)
    fmt.Printf("Received: %d\n", <-bufferedCh)

    // CHANNEL DIRECTIONS
    fmt.Println("\n=== CHANNEL DIRECTIONS ===")
    
    ch1 := make(chan string)
    
    go sender(ch1)   // send-only channel
    go receiver(ch1) // receive-only channel
    
    time.Sleep(2 * time.Second)

    // CLOSING CHANNELS
    fmt.Println("\n=== CLOSING CHANNELS ===")
    
    ch2 := make(chan int, 5)
    
    // Send some values
    go func() {
        for i := 1; i <= 5; i++ {
            ch2 <- i
            time.Sleep(100 * time.Millisecond)
        }
        close(ch2) // Close the channel
    }()
    
    // Receive until channel is closed
    for value := range ch2 {
        fmt.Printf("Received: %d\n", value)
    }
    
    // Check if channel is closed
    value, ok := <-ch2
    fmt.Printf("After close - value: %d, ok: %t\n", value, ok)

    // SELECT STATEMENT
    fmt.Println("\n=== SELECT STATEMENT ===")
    
    ch3 := make(chan string)
    ch4 := make(chan string)
    
    go func() {
        time.Sleep(1 * time.Second)
        ch3 <- "Message from ch3"
    }()
    
    go func() {
        time.Sleep(2 * time.Second)
        ch4 <- "Message from ch4"
    }()
    
    // Select waits for one of the channels to be ready
    for i := 0; i < 2; i++ {
        select {
        case msg1 := <-ch3:
            fmt.Printf("Received from ch3: %s\n", msg1)
        case msg2 := <-ch4:
            fmt.Printf("Received from ch4: %s\n", msg2)
        }
    }

    // SELECT WITH TIMEOUT
    fmt.Println("\n=== SELECT WITH TIMEOUT ===")
    
    ch5 := make(chan string)
    
    go func() {
        time.Sleep(3 * time.Second)
        ch5 <- "This will timeout"
    }()
    
    select {
    case msg := <-ch5:
        fmt.Printf("Received: %s\n", msg)
    case <-time.After(2 * time.Second):
        fmt.Println("Operation timed out")
    }

    // SELECT WITH DEFAULT
    fmt.Println("\n=== SELECT WITH DEFAULT ===")
    
    ch6 := make(chan string, 1)
    
    select {
    case msg := <-ch6:
        fmt.Printf("Received: %s\n", msg)
    default:
        fmt.Println("No message received (non-blocking)")
    }
    
    ch6 <- "Now there's a message"
    
    select {
    case msg := <-ch6:
        fmt.Printf("Received: %s\n", msg)
    default:
        fmt.Println("No message received")
    }

    // WORKER POOL PATTERN
    fmt.Println("\n=== WORKER POOL PATTERN ===")
    
    jobs := make(chan int, 10)
    results := make(chan int, 10)
    
    // Start workers
    for w := 1; w <= 3; w++ {
        go worker(w, jobs, results)
    }
    
    // Send jobs
    for j := 1; j <= 5; j++ {
        jobs <- j
    }
    close(jobs)
    
    // Collect results
    for a := 1; a <= 5; a++ {
        <-results
    }

    // PIPELINE PATTERN
    fmt.Println("\n=== PIPELINE PATTERN ===")
    
    numbers := generator(1, 2, 3, 4, 5)
    squares := squarer(numbers)
    
    for result := range squares {
        fmt.Printf("Square: %d\n", result)
    }

    // FAN-OUT FAN-IN PATTERN
    fmt.Println("\n=== FAN-OUT FAN-IN PATTERN ===")
    
    input := make(chan int, 5)
    
    // Send input
    go func() {
        for i := 1; i <= 5; i++ {
            input <- i
        }
        close(input)
    }()
    
    // Fan-out: multiple workers process the same input
    output1 := processor(input, 1)
    output2 := processor(input, 2)
    
    // Fan-in: merge outputs
    merged := merge(output1, output2)
    
    for result := range merged {
        fmt.Printf("Processed: %d\n", result)
    }

    // MUTEX FOR SHARED STATE
    fmt.Println("\n=== MUTEX FOR SHARED STATE ===")
    
    counter := &SafeCounter{}
    
    var wg2 sync.WaitGroup
    for i := 0; i < 10; i++ {
        wg2.Add(1)
        go func() {
            defer wg2.Done()
            for j := 0; j < 100; j++ {
                counter.Increment()
            }
        }()
    }
    
    wg2.Wait()
    fmt.Printf("Final counter value: %d\n", counter.Value())

    // READ-WRITE MUTEX
    fmt.Println("\n=== READ-WRITE MUTEX ===")
    
    cache := &Cache{data: make(map[string]string)}
    
    // Multiple readers
    for i := 1; i <= 3; i++ {
        go func(id int) {
            for j := 0; j < 3; j++ {
                value := cache.Get(fmt.Sprintf("key%d", j))
                fmt.Printf("Reader %d got: %s\n", id, value)
                time.Sleep(100 * time.Millisecond)
            }
        }(i)
    }
    
    // One writer
    go func() {
        for i := 0; i < 3; i++ {
            cache.Set(fmt.Sprintf("key%d", i), fmt.Sprintf("value%d", i))
            time.Sleep(200 * time.Millisecond)
        }
    }()
    
    time.Sleep(2 * time.Second)

    // CONTEXT FOR CANCELLATION
    fmt.Println("\n=== CONTEXT FOR CANCELLATION ===")
    
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    
    go longRunningTask(ctx)
    
    time.Sleep(3 * time.Second)

    // CONTEXT WITH VALUES
    fmt.Println("\n=== CONTEXT WITH VALUES ===")
    
    ctx2 := context.WithValue(context.Background(), "userID", "12345")
    processRequest(ctx2)

    // RACE CONDITION EXAMPLE
    fmt.Println("\n=== RACE CONDITION EXAMPLE ===")
    
    // Unsafe counter (race condition)
    unsafeCounter := 0
    var wg3 sync.WaitGroup
    
    for i := 0; i < 5; i++ {
        wg3.Add(1)
        go func() {
            defer wg3.Done()
            for j := 0; j < 1000; j++ {
                unsafeCounter++ // Race condition!
            }
        }()
    }
    
    wg3.Wait()
    fmt.Printf("Unsafe counter (race condition): %d\n", unsafeCounter)
    fmt.Println("(Expected 5000, but likely different due to race condition)")

    // ONCE - EXECUTE ONLY ONCE
    fmt.Println("\n=== SYNC.ONCE ===")
    
    var once sync.Once
    initFunction := func() {
        fmt.Println("Initialization function called")
    }
    
    var wg4 sync.WaitGroup
    for i := 0; i < 5; i++ {
        wg4.Add(1)
        go func(id int) {
            defer wg4.Done()
            once.Do(initFunction) // Only called once, no matter how many goroutines
            fmt.Printf("Goroutine %d finished\n", id)
        }(i)
    }
    
    wg4.Wait()

    fmt.Println("\n=== CONCURRENCY PATTERNS COMPLETE ===")
}

// HELPER FUNCTIONS FOR GOROUTINES

func sayHello() {
    fmt.Println("Hello from goroutine!")
}

func greetPerson(name string) {
    time.Sleep(500 * time.Millisecond)
    fmt.Printf("Hello, %s!\n", name)
}

// CHANNEL DIRECTION FUNCTIONS

func sender(ch chan<- string) { // send-only channel
    ch <- "Message from sender"
}

func receiver(ch <-chan string) { // receive-only channel
    msg := <-ch
    fmt.Printf("Receiver got: %s\n", msg)
}

// WORKER POOL FUNCTIONS

func worker(id int, jobs <-chan int, results chan<- int) {
    for job := range jobs {
        fmt.Printf("Worker %d processing job %d\n", id, job)
        time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
        results <- job * 2
    }
}

// PIPELINE FUNCTIONS

func generator(numbers ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range numbers {
            out <- n
        }
        close(out)
    }()
    return out
}

func squarer(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * n
        }
        close(out)
    }()
    return out
}

// FAN-IN FUNCTION

func processor(input <-chan int, id int) <-chan int {
    output := make(chan int)
    go func() {
        defer close(output)
        for n := range input {
            result := n * 10
            fmt.Printf("Processor %d: %d -> %d\n", id, n, result)
            output <- result
        }
    }()
    return output
}

func merge(channels ...<-chan int) <-chan int {
    output := make(chan int)
    var wg sync.WaitGroup
    
    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for value := range c {
                output <- value
            }
        }(ch)
    }
    
    go func() {
        wg.Wait()
        close(output)
    }()
    
    return output
}

// THREAD-SAFE COUNTER

type SafeCounter struct {
    mu    sync.Mutex
    value int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}

func (c *SafeCounter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}

// CACHE WITH READ-WRITE MUTEX

type Cache struct {
    mu   sync.RWMutex
    data map[string]string
}

func (c *Cache) Get(key string) string {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return c.data[key]
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = value
}

// CONTEXT FUNCTIONS

func longRunningTask(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            fmt.Println("Task cancelled:", ctx.Err())
            return
        default:
            fmt.Println("Working...")
            time.Sleep(500 * time.Millisecond)
        }
    }
}

func processRequest(ctx context.Context) {
    if userID := ctx.Value("userID"); userID != nil {
        fmt.Printf("Processing request for user: %s\n", userID)
    } else {
        fmt.Println("No user ID in context")
    }
}

// INIT FUNCTION TO SEED RANDOM
func init() {
    rand.Seed(time.Now().UnixNano())
}