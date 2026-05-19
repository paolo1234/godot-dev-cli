package tcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

type RequestPayload struct {
	Command string      `json:"command"`
	Params  interface{} `json:"params"`
}

// SendCommand connects to the TCP port, sends a command, waits for a newline-terminated response, and closes the connection.
func SendCommand(port int, command string, params interface{}, timeout time.Duration) (string, error) {
	address := fmt.Sprintf("127.0.0.1:%d", port)
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return "", fmt.Errorf("failed to connect to game interaction server at %s: %w. Is the game running with McpInteractionServer autoload?", address, err)
	}
	defer conn.Close()

	// Set read/write deadlines
	_ = conn.SetDeadline(time.Now().Add(timeout))

	payload := RequestPayload{
		Command: command,
		Params:  params,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request payload: %w", err)
	}

	// Send payload with newline
	_, err = conn.Write(append(payloadBytes, '\n'))
	if err != nil {
		return "", fmt.Errorf("failed to send command to game: %w", err)
	}

	// Read response (newline terminated)
	reader := bufio.NewReader(conn)
	responseLine, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read response from game: %w", err)
	}

	return responseLine, nil
}

// CheckPortAvailable returns true if the port is free to bind to on localhost
func CheckPortAvailable(port int) bool {
	address := fmt.Sprintf("127.0.0.1:%d", port)
	l, err := net.Listen("tcp", address)
	if err != nil {
		return false
	}
	l.Close()
	return true
}
