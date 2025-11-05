package main

import (
	"log"
	"net"
	"os"
	"strconv"
	"strings"
)

const ADDR = ":4781"
const BUFFSIZE = 2048

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		log.Fatal("Too few arguments")
	}

	if args[0] == "recv" {
		listener, err := net.Listen("tcp", ADDR)
		if err != nil {
			log.Fatal("Failed to listen")
		}
		defer listener.Close()

		peer, err := listener.Accept()
		if err != nil {
			log.Fatal("Failed to accept")
		}
		defer peer.Close()

		buf := make([]byte, BUFFSIZE)

		// Read the header (filename and size)
		n, err := peer.Read(buf)
		if err != nil {
			log.Fatal("Failed to read header")
		}

		// Parse header
		header := string(buf[:n])
		tokens := strings.Split(header, "\r\n")
		
		if len(tokens) < 2 {
			log.Fatal("Invalid request")
		}
		
		name := tokens[0]
		size, err := strconv.Atoi(tokens[1])
		if err != nil {
			log.Fatal("Invalid file size")
		}

		// File buffer
		fileData := make([]byte, 0, size)
		
		// If there's already some file data in the header
		if len(tokens) >= 3 && tokens[2] != "" {
			fileData = append(fileData, []byte(tokens[2])...)
		}

		// Receive remaining file data
		for len(fileData) < size {
			n, err := peer.Read(buf)
			if err != nil {
				log.Fatal("Failed to read file data")
			}
			fileData = append(fileData, buf[:n]...)
		}

		// Write to file
		outputFile, err := os.Create(name)
		if err != nil {
			log.Fatal("Failed to create file")
		}
		defer outputFile.Close()

		_, err = outputFile.Write(fileData)
		if err != nil {
			log.Fatal("Failed to write file")
		}

		log.Println("File received successfully")

	} else if args[0] == "send" {
		if len(args) < 3 {
			log.Fatal("Usage: send <address> <filename>")
		}
		
		peer, err := net.Dial("tcp", args[1] + ADDR)
		if err != nil {
			log.Fatal("Failed to connect")
		}
		defer peer.Close()

		// Open file
		file, err := os.Open(args[2])
		if err != nil {
			log.Fatal("Failed to open file")
		}
		defer file.Close()

		// Get file size
		fi, err := file.Stat()
		if err != nil {
			log.Fatal("Failed to get file info")
		}

		filesize := fi.Size()
	
		// Read file content
		fileContent := make([]byte, filesize)
		_, err = file.Read(fileContent)
		if err != nil {
			log.Fatal("Failed to read file")
		}

		// Send header (filename and size)
		header := args[2] + "\r\n" + strconv.FormatInt(filesize, 10) + "\r\n"
		_, err = peer.Write([]byte(header))
		if err != nil {
			log.Fatal("Failed to send header")
		}

		// Send file content
		_, err = peer.Write(fileContent)
		if err != nil {
			log.Fatal("Failed to send file")
		}

		log.Println("File sent successfully")
	} else {
		log.Fatal("Unknown mode. Use 'recv' or 'send'")
	}
}
