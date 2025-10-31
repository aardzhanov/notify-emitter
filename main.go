package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/aardzhanov/awesomeProject3/emitter"
	_ "github.com/lib/pq"
)

type User struct {
	Username string
	Address  int
	wg       *sync.WaitGroup
}

func MyFunction(val User) error {
	fmt.Println(">>>", val.Username, " - ", val.Address)
	if val.Address > 8 {
		fmt.Println("all users get")
		//val.wg.Done()
	}
	return nil
}

func main() {

	ctxTimeout, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	sigChan := emitter.NewEmitter[User](MyFunction, log.New(os.Stdout, "notify-emitter: ", log.LstdFlags))
	sigChan.EmmiterWork(ctxTimeout)

	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		//defer wg.Done()
		for i := 1; i < 10; i++ {
			time.Sleep(time.Second * 1)
			if err := sigChan.Push(User{
				Username: "aaa",
				Address:  i,
				wg:       &wg,
			}); err != nil {
				time.Sleep(time.Second * 1)
				wg.Done()
				break
			}
		}
	}()

	wg.Wait()

}
