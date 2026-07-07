# Go Queue
Multi backend queues for Golang


[![](https://pkg.go.dev/badge/github.com/nickalie/go-queue.svg)](https://pkg.go.dev/github.com/nickalie/go-queue)
[![CI](https://github.com/nickalie/go-queue/actions/workflows/ci.yml/badge.svg)](https://github.com/nickalie/go-queue/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/nickalie/go-queue/branch/main/graph/badge.svg)](https://codecov.io/gh/nickalie/go-queue)
[![Codacy Badge](https://api.codacy.com/project/badge/Grade/3ab58d8ce189430cac752b26465350d2)](https://www.codacy.com/app/nickalie/go-queue?utm_source=github.com&amp;utm_medium=referral&amp;utm_content=nickalie/go-queue&amp;utm_campaign=Badge_Grade)[![Go Report Card](https://goreportcard.com/badge/github.com/nickalie/go-queue)](https://goreportcard.com/report/github.com/nickalie/go-queue)

## Install

```go get github.com/nickalie/go-queue```

## Type-safe API

A generic `Queue[T]` wrapper provides compile-time type safety on top of any backend:

```go
q := queue.New[string]("messages")

if err := q.Put("hello"); err != nil {
	log.Fatal(err)
}

msg, err := q.Get() // msg is a string, no pointers or type assertions
if err != nil {
	log.Fatal(err)
}

fmt.Println(msg)
```

## Example of usage

```go
package main

import (
	"fmt"
	"github.com/nickalie/go-queue"
	"time"
)

func main() {
	for i := 0; i < 5; i++ {
		go consumer(i + 1)
	}

	producer()
}

func producer() {
	i := 0
	for {
		i++
		queue.Put("messages", fmt.Sprintf("message %d", i))
		time.Sleep(time.Second)
	}
}

func consumer(index int) {
	for {
		var message string
		queue.Get("messages", &message)

		fmt.Printf("Consumer %d got a message: %s\n", index, message)
		time.Sleep(2 * time.Second)
	}
}
```
