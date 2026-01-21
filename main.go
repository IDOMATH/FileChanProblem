package main

import (
	"fmt"
	"io"
	"os"
)

const fileName = "input2.txt"
const m = 11
const n = 4

// Every m bytes, read n bytes
func readFile(m, n int64, byteChan chan []byte, errChan chan error) {

	file, err := os.Open(fileName)
	if err != nil {
		errChan <- err
	}
	defer func() {
		file.Close()
		close(byteChan)
		close(errChan)
	}()

	fileInfo, err := file.Stat()
	fileLen := fileInfo.Size()

	for i := int64(0); i < fileLen; i += m {
		var bytesRead []byte
		if i+n > fileLen-1 {
			bytesRead = make([]byte, fileLen-n-1)
		} else {
			bytesRead = make([]byte, n)
		}
		_, err := file.ReadAt(bytesRead, i)
		if err == io.EOF {
			// fmt.Println("i: ", i, "len: ", fileLen, "read: ", string(bytesRead))
			byteChan <- bytesRead
		}
		if err != nil {
			errChan <- err
			return
		}
		// fmt.Println("i: ", i, "len: ", fileLen, "read: ", string(bytesRead))
		byteChan <- bytesRead

	}
}

func main() {
	byteChan := make(chan []byte)
	errChan := make(chan error)
	done := make(chan bool)

	go readFile(m, n, byteChan, errChan)
	go func() {
		for {
			msg, more := <-byteChan
			if more {
				fmt.Println("received: ", string(msg))
			} else {
				done <- true
			}

		}
	}()
	for err := range errChan {
		if err != nil {
			fmt.Printf("Error received: %v\n", err)
		}
	}

	<-done
}
