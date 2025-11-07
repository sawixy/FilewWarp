package main

import (
	"bufio"
	"filewarp/warp"
	"fmt"
	"net"
	"os"
	"strings"
)

const ADDR = ":52781"

func main() {
	fmt.Println("Welcome to FileWarp console")

	go sharer()
	
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		buf, err := reader.ReadString('\n')
		if err != nil {
			panic(err)
		}

		tokens := strings.Split(buf, " ")
		cmd := tokens[0]
		args := tokens[1:]

		switch cmd {
		case "create":
			if len(args) < 2 {
				if len(args) < 1{
					fmt.Println("No file name provided")
					continue
				}
				fmt.Println("No peer address provided")
				continue
			}
			warp, err := warp.NewWarp(args[0], args[1])

			if err != nil {
				fmt.Println(err)
				continue
			}

			err = warp.LoadToFile(args[0] + ".warp")
			if err != nil {
				fmt.Println("Failed: ", err)	
			} else {
				fmt.Println("Warp file created successfully")
			}
		case "download":
			if len(args) == 0{
				fmt.Println("No warp file provided")
			}
			warp, err := warp.LoadWarp(args[0])
			if err != nil {
				fmt.Println("Failed to read file", warp.Filename, "error:", err)
				continue
			}

			err = warp.Download()
			if err != nil {
				fmt.Println("Failed to download")
				continue
			}
		default:
			fmt.Println("Unknown command")
		}
	}
}

func sharer(){
	listener, err := net.Listen("tcp", ADDR)
	if err != nil {
		fmt.Println("Failed to start listener")
		return
	}
	defer listener.Close()
	for {
		peer, err := listener.Accept()
		if err != nil {
			fmt.Println("Failed to accept")
			continue
		}
		request := make([]byte, 2048)
		peer.Read(request)

		warp, err := warp.ParseWarp(string(request))
		file, err := os.Open(warp.Filename)
		buf := make([]byte, warp.Filesize)
		file.Read(buf)
		peer.Write([]byte(warp.Format() + string(buf)))
	}
}
