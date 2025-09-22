package client

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Options struct {
	Addr     string
	Username string
	Password string
	Timeout  time.Duration
}

type Client struct {
	conn           net.Conn
	reader         *bufio.Reader
	writer         *bufio.Writer
	authenticated  bool
	sessionToken   string
}

func NewClient(opts *Options) (*Client, error) {
	if opts == nil {
		opts = &Options{}
	}
	
	if opts.Addr == "" || opts.Username == "" || opts.Password == "" {
		err := godotenv.Load("client.env")
		if err == nil {
			if opts.Addr == "" {
				opts.Addr = os.Getenv("SERVER_ADDR")
			}
			if opts.Username == "" {
				opts.Username = os.Getenv("CLIENT_USERNAME")
			}
			if opts.Password == "" {
				opts.Password = os.Getenv("CLIENT_PASSWORD")
			}
		}
	}
	
	if opts.Addr == "" {
		opts.Addr = "localhost:8080"
	}
	
	if opts.Timeout == 0 {
		opts.Timeout = 5 * time.Second
	}
	
	conn, err := net.DialTimeout("tcp", opts.Addr, opts.Timeout)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Tidis server: %w", err)
	}
	
	client := &Client{
		conn:          conn,
		reader:        bufio.NewReader(conn),
		writer:        bufio.NewWriter(conn),
		authenticated: false,
	}
	
	if opts.Username != "" && opts.Password != "" {
		err = client.Authenticate(opts.Username, opts.Password)
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("authentication failed: %w", err)
		}
	}
	
	return client, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) Authenticate(username, password string) error {
	response, err := c.sendCommand("AUTH", username, password)
	if err != nil {
		return err
	}
	
	if strings.HasPrefix(response, "OK:") {
		c.authenticated = true
		if strings.Contains(response, "token:") {
			parts := strings.Split(response, "token:")
			if len(parts) > 1 {
				c.sessionToken = strings.TrimSpace(parts[1])
			}
		}
		return nil
	}
	
	return fmt.Errorf("authentication failed: %s", response)
}

func (c *Client) IsAuthenticated() bool {
	return c.authenticated
}

func (c *Client) Ping() (string, error) {
	return c.sendCommand("PING")
}

func (c *Client) Set(key, value string, expiration time.Duration) (string, error) {
	if expiration > 0 {
		return c.sendCommand("SET", key, value, "EX", strconv.FormatInt(int64(expiration.Seconds()), 10))
	}
	return c.sendCommand("SET", key, value)
}

func (c *Client) Get(key string) (string, error) {
	return c.sendCommand("GET", key)
}

func (c *Client) Delete(keys ...string) (int, error) {
	args := make([]string, len(keys)+1)
	args[0] = "DELETE"
	copy(args[1:], keys)
	
	result, err := c.sendCommand(args...)
	if err != nil {
		return 0, err
	}
	
	count, err := strconv.Atoi(result)
	if err != nil {
		return 0, fmt.Errorf("invalid delete response: %s", result)
	}
	
	return count, nil
}

func (c *Client) Exists(keys ...string) (int, error) {
	args := make([]string, len(keys)+1)
	args[0] = "EXISTS"
	copy(args[1:], keys)
	
	result, err := c.sendCommand(args...)
	if err != nil {
		return 0, err
	}
	
	count, err := strconv.Atoi(result)
	if err != nil {
		return 0, fmt.Errorf("invalid exists response: %s", result)
	}
	
	return count, nil
}

func (c *Client) Keys(pattern string) ([]string, error) {
	result, err := c.sendCommand("KEYS", pattern)
	if err != nil {
		return nil, err
	}
	
	if result == "(empty list or set)" {
		return []string{}, nil
	}
	
	keys := strings.Fields(result)
	return keys, nil
}

func (c *Client) TTL(key string) (int64, error) {
	result, err := c.sendCommand("TTL", key)
	if err != nil {
		return 0, err
	}
	
	ttl, err := strconv.ParseInt(result, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid TTL response: %s", result)
	}
	
	return ttl, nil
}

func (c *Client) sendCommand(args ...string) (string, error) {
	command := strings.Join(args, " ")
	
	_, err := c.writer.WriteString(command + "\n")
	if err != nil {
		return "", fmt.Errorf("failed to send command: %w", err)
	}
	
	err = c.writer.Flush()
	if err != nil {
		return "", fmt.Errorf("failed to flush command: %w", err)
	}
	
	response, err := c.reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}
	
	response = strings.TrimSpace(response)
	
	if strings.Contains(response, "Authentication required") {
		c.authenticated = false
		return "", fmt.Errorf("authentication required")
	}
	
	if strings.Contains(response, "Session expired") {
		c.authenticated = false
		return "", fmt.Errorf("session expired")
	}
	
	if strings.HasPrefix(response, "ERROR:") {
		return "", fmt.Errorf("server error: %s", response[6:])
	}
	
	return response, nil
}
