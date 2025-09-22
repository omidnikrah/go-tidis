package cmd

import (
	"strconv"
	"strings"

	"github.com/omidnikrah/go-tidis/auth"
	"github.com/omidnikrah/go-tidis/storage"
)

const (
	Set    = "SET"
	Get    = "GET"
	Delete = "DELETE"
	Exists = "EXISTS"
	Keys   = "KEYS"
	TTL    = "TTL"
	Ping   = "PING"
	Auth   = "AUTH"
	Quit   = "QUIT"
)

type CommandContext struct {
	Storage      *storage.Storage
	AuthManager  auth.AuthManager
	SessionToken string
	Authenticated bool
}

func ExecuteCommand(ctx *CommandContext, command []string) string {
	if len(command) == 0 {
		return "ERROR: Empty command"
	}

	switch strings.ToUpper(command[0]) {
	case Auth:
		return handleAuth(ctx, command)
	case Set:
		if authErr := requireAuth(ctx); authErr != "" {
			return authErr
		}
		return handleSet(ctx.Storage, command)
	case Get:
		if authErr := requireAuth(ctx); authErr != "" {
			return authErr
		}
		return handleGet(ctx.Storage, command)
	case Delete:
		if authErr := requireAuth(ctx); authErr != "" {
			return authErr
		}
		return handleDelete(ctx.Storage, command)
	case Exists:
		if authErr := requireAuth(ctx); authErr != "" {
			return authErr
		}
		return handleExists(ctx.Storage, command)
	case Keys:
		if authErr := requireAuth(ctx); authErr != "" {
			return authErr
		}
		return handleKeys(ctx.Storage, command)
	case TTL:
		if authErr := requireAuth(ctx); authErr != "" {
			return authErr
		}
		return handleTTL(ctx.Storage, command)
	case Ping:
		return "PONG"
	case Quit:
		return "OK"
	default:
		return "ERROR: Unknown command '" + command[0] + "'"
	}
}

func handleAuth(ctx *CommandContext, command []string) string {
	if len(command) < 3 {
		return "ERROR: AUTH command requires username and password"
	}
	
	username := command[1]
	password := command[2]
	
	token, err := ctx.AuthManager.Authenticate(username, password)
	if err != nil {
		return "ERROR: Authentication failed: " + err.Error()
	}
	
	ctx.SessionToken = token
	ctx.Authenticated = true
	
	return "OK: Authentication successful"
}

func requireAuth(ctx *CommandContext) string {
	if !ctx.Authenticated {
		return "ERROR: Authentication required. Use AUTH <username> <password>"
	}
	
	if !ctx.AuthManager.ValidateSession(ctx.SessionToken) {
		ctx.Authenticated = false
		ctx.SessionToken = ""
		return "ERROR: Session expired. Please authenticate again."
	}
	
	return ""
}

func handleSet(storage *storage.Storage, command []string) string {
	if len(command) < 3 {
		return "ERROR: SET requires at least 2 arguments (key value)"
	}

	var expire int64 = 0
	if len(command) > 3 {
		if len(command) == 5 && strings.ToUpper(command[3]) == "EX" {
			var err error
			expire, err = strconv.ParseInt(command[4], 10, 64)
			if err != nil {
				return "ERROR: Invalid expire value"
			}
		} else if len(command) == 4 {
			var err error
			expire, err = strconv.ParseInt(command[3], 10, 64)
			if err != nil {
				return "ERROR: Invalid expire value"
			}
		}
	}

	storage.Set(command[1], command[2], expire)
	return "OK"
}

func handleGet(storage *storage.Storage, command []string) string {
	if len(command) < 2 {
		return "ERROR: GET requires 1 argument (key)"
	}

	value, exists := storage.Get(command[1])
	if !exists {
		return "(nil)"
	}
	return value
}

func handleDelete(storage *storage.Storage, command []string) string {
	if len(command) < 2 {
		return "ERROR: DELETE requires at least 1 argument (key)"
	}

	deleted := 0
	for i := 1; i < len(command); i++ {
		if storage.Delete(command[i]) {
			deleted++
		}
	}
	return strconv.Itoa(deleted)
}

func handleExists(storage *storage.Storage, command []string) string {
	if len(command) < 2 {
		return "ERROR: EXISTS requires at least 1 argument (key)"
	}

	count := 0
	for i := 1; i < len(command); i++ {
		if storage.Exists(command[i]) {
			count++
		}
	}
	return strconv.Itoa(count)
}

func handleKeys(storage *storage.Storage, command []string) string {
	if len(command) < 2 {
		return "ERROR: KEYS requires 1 argument (pattern)"
	}

	pattern := command[1]
	keys := storage.Keys()
	
	var matched []string
	for _, key := range keys {
		if matchPattern(key, pattern) {
			matched = append(matched, key)
		}
	}
	
	if len(matched) == 0 {
		return "(empty list or set)"
	}
	
	result := ""
	for i, key := range matched {
		if i > 0 {
			result += " "
		}
		result += key
	}
	return result
}

func handleTTL(storage *storage.Storage, command []string) string {
	if len(command) < 2 {
		return "ERROR: TTL requires 1 argument (key)"
	}

	ttl := storage.TTL(command[1])
	return strconv.FormatInt(ttl, 10)
}

func matchPattern(key, pattern string) bool {
	if pattern == "*" {
		return true
	}
	
	if strings.Contains(pattern, "*") {
		parts := strings.Split(pattern, "*")
		if len(parts) == 2 {
			return strings.HasPrefix(key, parts[0]) && strings.HasSuffix(key, parts[1])
		}
	}
	
	return key == pattern
}

