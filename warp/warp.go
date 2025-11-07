package warp

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

const (
	BUFFSIZE int = 1024
	SEPARATOR string = "\r\n"
)

type Warp struct {
	Filename string
	Peer     string
	Filesize int64
}

func NewWarp(Filename string, Peer string) (Warp, error) {
	filestat, err := os.Stat(Filename)
	if err != nil {
		return Warp {}, fmt.Errorf("Failed to get file stats")
	}

	return Warp{
		Filename: Filename,
		Peer:     Peer,
		Filesize: filestat.Size(),
	}, nil
}

func (w *Warp) LoadToFile (warpFilename string) error {
	file, err := os.Create(warpFilename)
	if err != nil {
		return err
	}
	
	content := w.Format()

	file.Write([]byte(content))

	return nil
}

func LoadWarp(path string) (Warp, error) {
	file, err := os.Open(path)
	if err != nil {
		return Warp {}, err
	}

	filestat, err := file.Stat()
	if err != nil {
		return Warp {}, err
	}

	Filesize := filestat.Size()

	buf := make([]byte, Filesize)
	file.Read(buf)

	warp, err := ParseWarp(string(buf))
	if err != nil {
		return Warp {}, err
	}

	return warp, nil
}

func (w *Warp) Download() error {
	conn, err := net.Dial("tcp", w.Peer)
	if err != nil {
		return err
	}

	conn.Write([]byte(w.Format()))

	buf := make([]byte, BUFFSIZE)

	// File size parsing
	n, err := conn.Read(buf)
	if err != nil {
		return err
	}

	tokens := strings.Split(string(buf[:n]), "\r\n")
	Filesize, err := strconv.Atoi(tokens[0])

	if err != nil {
		return err
	}

	// File data parsing
	filedata := make([]byte, Filesize)
	var total int = 0

	if len(tokens) == 2 {
		filedata = append(filedata, []byte(tokens[1])...)
	}

	for total < Filesize {
		n, err := conn.Read(buf)
		if err != nil {
			panic("Failed to read file data")
		}
		total += n
		filedata = append(filedata, buf[:n]...)
	}

	file, err := os.Create(w.Filename)
	file.Write(filedata)

	return nil
}

func (w *Warp) Format() string {
	var protocol []string = []string{
		w.Filename,
		w.Peer,
		strconv.FormatInt(w.Filesize, 10),
	} 

	content := strings.Join(protocol, SEPARATOR)
	content += SEPARATOR

	return content
}

func ParseWarp(content string) (Warp, error) {
	tokens := strings.Split(content, SEPARATOR)
	
	if len(tokens) < 2 {
		return Warp {}, fmt.Errorf("Invalid warp protocol (Not enoght token)")	
	}

	Filename := tokens[0]
	var Filesize, err = strconv.ParseInt(tokens[1], 10, 64)
	if err != nil {
		return Warp {}, fmt.Errorf("Invalid warp protocol (invalid Filesize)")
	}
	Peer := tokens[2]

	return Warp {
		Filename: Filename,
		Peer: Peer,
		Filesize: Filesize,
	}, nil
}
