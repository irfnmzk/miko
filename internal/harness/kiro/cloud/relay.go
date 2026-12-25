package cloud

import (
	"bufio"
	_ "embed"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/computer"
)

const (
	relayHeaderLength = 8
	relayChunk        = 32 * 1024
	relayMessageLimit = 1 << 20
	relayDialTimeout  = 5 * time.Second
)

//go:embed relay.py
var relayScript string

type relay struct {
	pipe        *computer.Pipe
	input       *bufio.Reader
	address     string
	writing     sync.Mutex
	mutex       sync.Mutex
	connections map[uint32]net.Conn
}

func startRelay(pipe *computer.Pipe, address string, ended chan<- struct{}) (int, error) {
	opened := &relay{pipe: pipe, input: bufio.NewReader(pipe.Output), address: address, connections: map[uint32]net.Conn{}}
	greeting, err := opened.input.ReadString('\n')
	if err != nil {
		return 0, fmt.Errorf("start the tools relay: %w: %s", err, strings.TrimSpace(greeting))
	}
	port, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(greeting), "port "))
	if err != nil {
		return 0, fmt.Errorf("start the tools relay: unexpected answer %q", greeting)
	}
	go func() {
		opened.serve()
		close(ended)
	}()
	return port, nil
}

func (open *relay) serve() {
	defer open.closeAll()
	header := make([]byte, relayHeaderLength)
	for {
		if _, err := io.ReadFull(open.input, header); err != nil {
			return
		}
		number, length := binary.BigEndian.Uint32(header), binary.BigEndian.Uint32(header[4:])
		if length > relayMessageLimit {
			return
		}
		data := make([]byte, length)
		if _, err := io.ReadFull(open.input, data); err != nil {
			return
		}
		open.deliver(number, data)
	}
}

func (open *relay) deliver(number uint32, data []byte) {
	if len(data) == 0 {
		open.drop(number)
		return
	}
	connection, err := open.connectionFor(number)
	if err == nil {
		_, err = connection.Write(data)
	}
	if err != nil {
		open.drop(number)
		open.send(number, nil)
	}
}

func (open *relay) connectionFor(number uint32) (net.Conn, error) {
	open.mutex.Lock()
	defer open.mutex.Unlock()
	if known, found := open.connections[number]; found {
		return known, nil
	}
	connection, err := net.DialTimeout("tcp", open.address, relayDialTimeout)
	if err != nil {
		return nil, err
	}
	open.connections[number] = connection
	go open.answer(number, connection)
	return connection, nil
}

func (open *relay) answer(number uint32, connection net.Conn) {
	buffer := make([]byte, relayChunk)
	for {
		count, err := connection.Read(buffer)
		if count > 0 && open.send(number, buffer[:count]) != nil {
			return
		}
		if err != nil {
			open.drop(number)
			open.send(number, nil)
			return
		}
	}
}

func (open *relay) send(number uint32, data []byte) error {
	message := make([]byte, relayHeaderLength+len(data))
	binary.BigEndian.PutUint32(message, number)
	binary.BigEndian.PutUint32(message[4:], uint32(len(data)))
	copy(message[relayHeaderLength:], data)
	open.writing.Lock()
	defer open.writing.Unlock()
	_, err := open.pipe.Input.Write(message)
	return err
}

func (open *relay) drop(number uint32) {
	open.mutex.Lock()
	defer open.mutex.Unlock()
	if connection, found := open.connections[number]; found {
		connection.Close()
		delete(open.connections, number)
	}
}

func (open *relay) closeAll() {
	open.pipe.Close()
	open.mutex.Lock()
	defer open.mutex.Unlock()
	for _, connection := range open.connections {
		connection.Close()
	}
}
