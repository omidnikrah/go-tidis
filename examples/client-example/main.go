package main

import (
	"fmt"
	"log"
	"time"

	"github.com/omidnikrah/go-tidis/client"
)

func main() {
	c, err := client.NewClient(&client.Options{
		Addr: "localhost:8080",
	})
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer c.Close()

	pong, err := c.Ping()
	if err != nil {
		log.Fatalf("Ping failed: %v", err)
	}
	fmt.Printf("Ping response: %s\n", pong)

	_, err = c.Set("name", "Tidis", 0)
	if err != nil {
		log.Fatalf("Set failed: %v", err)
	}
	fmt.Println("Set name = Tidis")

	_, err = c.Set("version", "1.0.0", 10*time.Second)
	if err != nil {
		log.Fatalf("Set failed: %v", err)
	}
	fmt.Println("Set version = 1.0.0 (expires in 10s)")

	name, err := c.Get("name")
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}
	fmt.Printf("Get name: %s\n", name)

	version, err := c.Get("version")
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}
	fmt.Printf("Get version: %s\n", version)

	ttl, err := c.TTL("version")
	if err != nil {
		log.Fatalf("TTL failed: %v", err)
	}
	fmt.Printf("TTL for version: %d seconds\n", ttl)

	keys, err := c.Keys("*")
	if err != nil {
		log.Fatalf("Keys failed: %v", err)
	}
	fmt.Printf("All keys: %v\n", keys)

	exists, err := c.Exists("name", "version", "nonexistent")
	if err != nil {
		log.Fatalf("Exists failed: %v", err)
	}
	fmt.Printf("Exists count: %d\n", exists)

	deleted, err := c.Delete("name")
	if err != nil {
		log.Fatalf("Delete failed: %v", err)
	}
	fmt.Printf("Deleted %d keys\n", deleted)

	name, err = c.Get("name")
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}
	fmt.Printf("Get deleted name: %s\n", name)

	fmt.Println("Client example completed successfully!")
}
