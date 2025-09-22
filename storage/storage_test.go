package storage

import (
	"fmt"
	"testing"
	"time"
)

func TestStorage_SetAndGet(t *testing.T) {
	storage := NewStorage()
	
	// Test basic set and get
	storage.Set("key1", "value1", 0)
	value, exists := storage.Get("key1")
	
	if !exists {
		t.Error("Expected key1 to exist")
	}
	if value != "value1" {
		t.Errorf("Expected value1, got %s", value)
	}
}

func TestStorage_Delete(t *testing.T) {
	storage := NewStorage()
	
	// Set a key and then delete it
	storage.Set("key1", "value1", 0)
	deleted := storage.Delete("key1")
	
	if !deleted {
		t.Error("Expected deletion to succeed")
	}
	
	_, exists := storage.Get("key1")
	if exists {
		t.Error("Expected key1 to be deleted")
	}
}

func TestStorage_Exists(t *testing.T) {
	storage := NewStorage()
	
	// Test non-existent key
	if storage.Exists("nonexistent") {
		t.Error("Expected nonexistent key to not exist")
	}
	
	// Test existing key
	storage.Set("key1", "value1", 0)
	if !storage.Exists("key1") {
		t.Error("Expected key1 to exist")
	}
}

func TestStorage_Expiration(t *testing.T) {
	storage := NewStorage()
	
	// Set a key with 1 second expiration
	storage.Set("expiring", "value", 1)
	
	// Should exist immediately
	if !storage.Exists("expiring") {
		t.Error("Expected expiring key to exist immediately")
	}
	
	// Check TTL before expiration
	ttl := storage.TTL("expiring")
	if ttl <= 0 {
		t.Errorf("Expected positive TTL, got %d", ttl)
	}
	
	// Wait for expiration
	time.Sleep(1100 * time.Millisecond)
	
	// Check TTL after expiration - should indicate expired
	ttl = storage.TTL("expiring")
	if ttl != -2 {
		t.Errorf("Expected TTL -2 after expiration, got %d", ttl)
	}
}

func TestStorage_TTL(t *testing.T) {
	storage := NewStorage()
	
	// Test non-existent key
	ttl := storage.TTL("nonexistent")
	if ttl != -2 {
		t.Errorf("Expected TTL -2 for non-existent key, got %d", ttl)
	}
	
	// Test key without expiration
	storage.Set("permanent", "value", 0)
	ttl = storage.TTL("permanent")
	if ttl != -1 {
		t.Errorf("Expected TTL -1 for permanent key, got %d", ttl)
	}
	
	// Test key with expiration
	storage.Set("expiring", "value", 10)
	ttl = storage.TTL("expiring")
	if ttl <= 0 || ttl > 10 {
		t.Errorf("Expected TTL between 1-10 seconds, got %d", ttl)
	}
}

func TestStorage_Keys(t *testing.T) {
	storage := NewStorage()
	
	// Add some keys
	storage.Set("key1", "value1", 0)
	storage.Set("key2", "value2", 0)
	storage.Set("expiring", "value", 1)
	
	keys := storage.Keys()
	if len(keys) < 2 {
		t.Errorf("Expected at least 2 keys, got %d", len(keys))
	}
	
	// Wait for expiration and check again
	time.Sleep(1100 * time.Millisecond)
	keys = storage.Keys()
	if len(keys) < 2 {
		t.Errorf("Expected at least 2 keys after expiration, got %d", len(keys))
	}
}

func TestStorage_Concurrency(t *testing.T) {
	storage := NewStorage()
	
	// Test concurrent access
	done := make(chan bool, 10)
	
	for i := 0; i < 10; i++ {
		go func(i int) {
			key := fmt.Sprintf("key%d", i)
			storage.Set(key, fmt.Sprintf("value%d", i), 0)
			value, exists := storage.Get(key)
			if !exists || value != fmt.Sprintf("value%d", i) {
				t.Errorf("Concurrency test failed for key %s", key)
			}
			done <- true
		}(i)
	}
	
	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}
