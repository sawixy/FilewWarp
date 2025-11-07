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
	defer file.Close()
	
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
    defer conn.Close()

    conn.Write([]byte(w.Format()))

    fileData := make([]byte, w.Filesize)
    var received int64 = 0
    
    for received < w.Filesize {
        n, err := conn.Read(fileData[received:])
        if err != nil {
            return fmt.Errorf("failed to read file data: %v", err)
        }
        received += int64(n)
    }

    file, err := os.Create(w.Filename)
    if err != nil {
        return err
    }
    defer file.Close()
    
    _, err = file.Write(fileData)
    return err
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
    tokens := strings.Split(strings.TrimSpace(content), SEPARATOR)
    
    if len(tokens) < 3 {
        return Warp{}, fmt.Errorf("invalid warp protocol (not enough tokens)")    
    }

    Filename := tokens[0]
    Peer := tokens[1]
    Filesize, err := strconv.ParseInt(tokens[2], 10, 64)
    if err != nil {
        return Warp{}, fmt.Errorf("invalid warp protocol (invalid Filesize)")
    }

    return Warp{
        Filename: Filename,
        Peer:     Peer,
        Filesize: Filesize,
    }, nil
}
