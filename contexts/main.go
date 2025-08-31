package main

import (
	"context"
	"fmt"
	"time"
)

func doSomething(ctx context.Context) {
	ctx, cancelCtx := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancelCtx()

	printCh := make(chan int)
	go doAnother(ctx, printCh)

	for num := 1; num <= 3; num++ {
		select {
			case printCh <- num:
				time.Sleep(1 * time.Second)
			case <-ctx.Done():
				break
		}
	}

	cancelCtx()

	time.Sleep(100 * time.Millisecond)
	fmt.Printf("doSomething: Finished\n")
}

func doAnother(ctx context.Context, printCh <-chan int) {
	for {
		select {
			case <-ctx.Done():
				if err := ctx.Err(); err != nil {
					fmt.Printf("doAnother err: %s\n", err)
				}
				fmt.Printf("doAnother: finished\n")
				return
			case num := <-printCh:
				fmt.Printf("doAnother: %d\n", num)
		}
	}
}

func main() {
	ctx := context.Background()

	ctx = context.WithValue(ctx, "key", "value")

	doSomething(ctx)
}



// context.TODO() is a way to create an empty or starting context.
// You can use it as a placeholder when you're not sure which context to use.

// context.Background() function create an empty context like context.TODO() does
// but it's designed to be used where you intend to start a known context.
// Fundamentally the two functions do the same thing. The biggest different is how you
// signal your intent to other developers. if you're unsure which one to use
// context.Background() is good as default option.

// When you're using contexts, it's important to know that values stored in a specific Context are immutable.
// When you context.WithValue(ctx, key, value) you pass parent ctx and method does not change parent context
// Instead of that it wraps parent Context with another one and set your key value there

// context.WithCancel(ctx) returns a child Context and Cancel function. When you call Cancel function it will close
// the Context and its childs. context.Done() is helpful method that returns if Context is closed.
// context.Err() method returns a err string or nil if Context was closed with error.

// context.WithDeadline(ctx, time.Time) returns a child Context and Cancel function and
// has the specific time when Context will be closed,
// If you know how much time this Context must exist you should(may) use this method. But in other options you should use
// context.WithCancel(ctx)

// context.WithTimeout(ctx, time.Duration) returns a child Context and Cancel function and do the same as context.WithDeadline
// but you do not need to do math by yourself it will do this method instead.
