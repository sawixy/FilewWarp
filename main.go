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
	go sharer()
	fmt.Println("Welcome to FileWarp console")

	w, _ := warp.LoadWarp("file.warp")
	fmt.Println("filename:", w.Filename)
	fmt.Println("filesize:", w.Filesize)
	fmt.Println("peer:", w.Peer)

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
				if len(args) < 1 {
					fmt.Println("No file name provided")
					continue
				}
				fmt.Println("No peer address provided")
				continue
			}
			
			filename := strings.TrimSpace(args[0])
			peerAddr := strings.TrimSpace(args[1])
			
			if _, err := os.Stat(filename); os.IsNotExist(err) {
				fmt.Println("File does not exist:", filename)
				continue
			}
			
			warp, err := warp.NewWarp(filename, peerAddr)
			if err != nil {
				fmt.Println("Failed to create warp:", err)
				continue
			}
			
			warpFilename := filename + ".warp"
			err = warp.LoadToFile(warpFilename)
			if err != nil {
				fmt.Println("Failed to save warp file:", err)    
			} else {
				fmt.Println("Warp file created successfully:", warpFilename)
			}
		case "download":
			if len(args) == 0 {
				fmt.Println("No warp file provided")
				continue
			}
			
			warpFilename := strings.TrimSpace(args[0])
			warp, err := warp.LoadWarp(warpFilename)
			if err != nil {
				fmt.Printf("Failed to read warp file '%s': %v\n", warpFilename, err)
				continue
			}
			
			fmt.Printf("Downloading %s from %s...\n", warp.Filename, warp.Peer)
			err = warp.Download()
			if err != nil {
				fmt.Println("Failed to download:", err)
				continue
			}
			fmt.Println("Download completed successfully")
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
    
    fmt.Println("Sharer listening on", ADDR)
    
    for {
        peer, err := listener.Accept()
        if err != nil {
            fmt.Println("Failed to accept")
            continue
        }
        go handleConnection(peer)
    }
}

func handleConnection(conn net.Conn) {
    defer conn.Close()
    
    buf := make([]byte, 2048)
    n, err := conn.Read(buf)
    if err != nil {
        fmt.Println("Failed to read request:", err)
        return
    }
    
    request := string(buf[:n])
    warp, err := warp.ParseWarp(request)
    if err != nil {
        fmt.Println("Failed to parse warp:", err)
        return
    }
    
    file, err := os.Open(warp.Filename)
    if err != nil {
        fmt.Println("Failed to open file:", err)
        return
    }
    defer file.Close()
    
    fileData := make([]byte, warp.Filesize)
    _, err = file.Read(fileData)
    if err != nil {
        fmt.Println("Failed to read file:", err)
        return
    }
    
    response := string(fileData)
    _, err = conn.Write([]byte(response))
    if err != nil {
        fmt.Println("Failed to send data:", err)
    }
}
