package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, _ := context.WithTimeout(
		context.Background(), time.Second)
	fmt.Println(ctx.Err())
}
