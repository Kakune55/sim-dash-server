package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go.bug.st/serial"
)

type SerialClient struct {
	portName string
	baudRate int
	port     serial.Port
	reader   *bufio.Reader
}

func NewSerialClient(portName string, baudRate int) *SerialClient {
	return &SerialClient{portName: portName, baudRate: baudRate}
}

func (c *SerialClient) Open() error {
	return c.open(true)
}

func (c *SerialClient) OpenForProbe() error {
	return c.open(false)
}

func (c *SerialClient) open(fullOpen bool) error {
	mode := &serial.Mode{BaudRate: c.baudRate}
	port, err := serial.Open(c.portName, mode)
	if err != nil {
		return fmt.Errorf("open serial %s: %w", c.portName, err)
	}
	_ = port.SetReadTimeout(250 * time.Millisecond)
	c.port = port
	c.reader = bufio.NewReader(port)
	if fullOpen {
		time.Sleep(time.Second)
	} else {
		time.Sleep(250 * time.Millisecond)
	}
	return nil
}

func (c *SerialClient) Close() {
	if c.port != nil {
		_ = c.port.Close()
	}
}

func (c *SerialClient) Reopen() {
	c.Close()
	time.Sleep(time.Second)
	if err := c.Open(); err != nil {
		log.Printf("reopen serial failed: %v", err)
	}
}

func (c *SerialClient) Send(command string) error {
	return c.SendExpect(command, "")
}

func (c *SerialClient) SendExpect(command, expectedPrefix string) error {
	if c.port == nil {
		return errors.New("serial port is not open")
	}

	if _, err := c.port.Write([]byte(command + "\n")); err != nil {
		return err
	}

	deadline := time.Now().Add(defaultSerialTimeout)
	for time.Now().Before(deadline) {
		line, err := c.reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) || strings.Contains(strings.ToLower(err.Error()), "timeout") {
				continue
			}
			return err
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "ERR") {
			return fmt.Errorf("%s -> %s", command, line)
		}
		if strings.HasPrefix(line, "OK") {
			if expectedPrefix == "" || strings.HasPrefix(line, expectedPrefix) {
				return nil
			}
			log.Printf("device: %s", line)
			continue
		}
		log.Printf("device: %s", line)
	}

	if expectedPrefix != "" {
		return fmt.Errorf("%s timed out waiting for %s", command, expectedPrefix)
	}
	return fmt.Errorf("%s timed out waiting for OK", command)
}

func (c *SerialClient) ProbePing() error {
	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		if err := c.SendExpect("PING", "OK PONG"); err == nil {
			return nil
		} else {
			lastErr = err
		}
		time.Sleep(200 * time.Millisecond)
	}
	return lastErr
}
