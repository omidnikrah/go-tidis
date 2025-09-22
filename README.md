# 🚀 Tidis

> **A Tiny Redis-like Server** - Lightweight, fast, and thread-safe in-memory key-value store

---

## ✨ Features

- 🔒 **Thread-safe operations** with RWMutex
- ⏰ **Automatic expiration** with background cleanup
- 🌐 **Concurrent connection handling**
- 📡 **Redis-like commands** (SET, GET, DELETE, EXISTS, KEYS, TTL, PING)
- 🚀 **Simple TCP protocol**
- 🛡️ **Built-in authentication**

---

## 🚀 Quick Start

### 1. Clone & Run Server
```bash
git clone https://github.com/omidnikrah/go-tidis.git
cd go-tidis
go run examples/server-example/main.go
```

### 2. Test with Client
```bash
# In another terminal
go run examples/client-example/main.go
```

### 3. Build & Deploy
```bash
# Build server
go build -o tidis-server examples/server-example/main.go

# Run server
./tidis-server
```

---

## 📋 Available Commands

| Command | Description | Example |
|---------|-------------|---------|
| `SET key value [EX seconds]` | Set key-value with optional expiration | `SET mykey hello EX 10` |
| `GET key` | Get value for a key | `GET mykey` |
| `DELETE key [key ...]` | Delete one or more keys | `DELETE mykey` |
| `EXISTS key [key ...]` | Check if keys exist | `EXISTS mykey` |
| `KEYS pattern` | List keys matching pattern | `KEYS *` |
| `TTL key` | Get time to live for a key | `TTL mykey` |
| `PING` | Test connection | `PING` |
| `QUIT` | Close connection | `QUIT` |

---

## 💻 Usage Examples

### Basic Operations
```bash
# Set a key with expiration
SET mykey hello EX 10

# Get a value
GET mykey

# List all keys
KEYS *

# Check TTL
TTL mykey
```

### Go Client Usage
```go
package main

import (
    "fmt"
    "time"
    "github.com/omidnikrah/go-tidis/client"
)

func main() {
    c, err := client.NewClient(&client.Options{
        Addr: "localhost:8080",
    })
    if err != nil {
        log.Fatal(err)
    }
    defer c.Close()

    // Set a key
    c.Set("name", "Tidis", 0)
    
    // Get a key
    value, _ := c.Get("name")
    fmt.Println(value) // Output: Tidis
    
    // Set with expiration
    c.Set("temp", "data", 10*time.Second)
}
```

---

## 🏗️ Architecture

### Package Responsibilities

- **`storage`** - Pure storage engine (data structures, persistence, expiration)
- **`cmd`** - Command processing and protocol handling
- **`server`** - Network server implementation
- **`client`** - Redis-like client library
- **`auth`** - Authentication and authorization

---

## 🔧 Configuration

### Environment Variables

Create a `.env` file in your project root:

```env
# Server Configuration
SERVER_PORT=8080
SERVER_USERNAME=admin
SERVER_PASSWORD=your_secure_password_here
```

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
