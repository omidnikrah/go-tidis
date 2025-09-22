package storage

import (
	"sync"
	"time"
)

type entity struct {
	value  []byte
	expire int64
}

type Storage struct {
	mu   sync.RWMutex
	data map[string]entity
}

func NewStorage() *Storage {
	s := &Storage{
		data: make(map[string]entity),
	}

	go s.cleanupExpired()
	return s
}

func (s *Storage) Set(key string, value string, expire int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if expire > 0 {
		expire = time.Now().Unix() + expire
	}
	
	s.data[key] = entity{value: []byte(value), expire: expire}
}

func (s *Storage) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	entity, exists := s.data[key]
	if !exists {
		return "", false
	}
	
	if entity.expire != 0 && entity.expire < time.Now().Unix() {
		return "", false
	}
	
	return string(entity.value), true
}

func (s *Storage) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	_, exists := s.data[key]
	if exists {
		delete(s.data, key)
		return true
	}
	return false
}

func (s *Storage) Exists(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	entity, exists := s.data[key]
	if !exists {
		return false
	}
	
	if entity.expire != 0 && entity.expire < time.Now().Unix() {
		return false
	}
	
	return true
}

func (s *Storage) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	
	for range ticker.C {
		s.mu.Lock()
		now := time.Now().Unix()
		for key, entity := range s.data {
			if entity.expire != 0 && entity.expire < now {
				delete(s.data, key)
			}
		}
		s.mu.Unlock()
	}
}

func (s *Storage) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var keys []string
	now := time.Now().Unix()
	
	for key, entity := range s.data {
		if entity.expire == 0 || entity.expire >= now {
			keys = append(keys, key)
		}
	}
	
	return keys
}

func (s *Storage) TTL(key string) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	entity, exists := s.data[key]
	if !exists {
		return -2 
	}
	
	if entity.expire == 0 {
		return -1 
	}
	
	ttl := entity.expire - time.Now().Unix()
	if ttl <= 0 {
		return -2 
	}
	
	return ttl
}