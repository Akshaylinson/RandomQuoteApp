package main

import (
    "fmt"
    "math/rand"
    "time"
)

func main() {
    // Seed the random generator with current time
    rand.Seed(time.Now().UnixNano())

    // List of quotes
    quotes := []string{
        "The best way to get started is to quit talking and begin doing.",
        "Don’t let yesterday take up too much of today.",
        "It’s not whether you get knocked down, it’s whether you get up.",
        "If you are working on something exciting, it will keep you motivated.",
        "Success is not in what you have, but who you are.",
        "The harder you work for something, the greater you’ll feel when you achieve it.",
        "Dream bigger. Do bigger.",
    }

    // Pick a random index
    randomIndex := rand.Intn(len(quotes))

    // Print the random quote
    fmt.Println("💡 Random Quote for You:")
    fmt.Println(quotes[randomIndex])
}
