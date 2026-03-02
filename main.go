package main

import (
	"bufio"
	"fmt"
	"math"
	"net"
	"os"
	"time"
)

func scan(list []string) {
	channel := make(chan []string)

	limit := make(chan struct{}, 100)

	go func() {
		for i, val := range list {
			fmt.Printf("\r%d", i)
			limit <- struct{}{}
			go func(target string) {
				conn, err := net.DialTimeout("tcp", target, time.Millisecond*500)
				if err == nil {
					channel <- []string{target, "open"}
					conn.Close()
				} else {
					channel <- []string{target, "close"}
				}
				<-limit
			}(val)
		}
	}()

	for i := 0; i < len(list); i++ {
		result := <-channel
		if result[1] == "open" {
			fmt.Printf("\t%s - open\n", result[0])
		}
	}

	fmt.Print("\n")

}

func setPorts() []string {
	result := make([]string, 0)
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("base > ")
	if scanner.Scan() {
		base := scanner.Text()
		for i := 1001.0; i < math.Pow(2, 16); i++ {
			result = append(result, fmt.Sprintf("%s:%d", base, int(i)))
		}
	}

	return result
}

func main() {
	adrs := setPorts()
	scan(adrs)

	os.Exit(0)
}
