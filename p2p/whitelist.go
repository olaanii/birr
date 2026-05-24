package p2p

import (
	"bufio"
	"errors"
	"net"
	"os"
	"strings"
	"sync"
)

var (
	ErrIPNotWhitelisted = errors.New("IP not whitelisted")
)

// Whitelist manages IP whitelisting
type Whitelist struct {
	allowedIPs map[string]bool
	cidrs      []*net.IPNet
	mu         sync.RWMutex
}

// NewWhitelist creates a new whitelist
func NewWhitelist() *Whitelist {
	return &Whitelist{
		allowedIPs: make(map[string]bool),
		cidrs:      make([]*net.IPNet, 0),
	}
}

// AddIP adds an IP address to the whitelist
func (w *Whitelist) AddIP(ip string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.allowedIPs[ip] = true
}

// RemoveIP removes an IP address from the whitelist
func (w *Whitelist) RemoveIP(ip string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	delete(w.allowedIPs, ip)
}

// AddCIDR adds a CIDR range to the whitelist
func (w *Whitelist) AddCIDR(cidr string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return err
	}

	w.cidrs = append(w.cidrs, ipNet)
	return nil
}

// IsAllowed checks if an IP address is whitelisted
func (w *Whitelist) IsAllowed(ipStr string) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()

	// Check exact IP match
	if w.allowedIPs[ipStr] {
		return true
	}

	// Check CIDR ranges
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}

	for _, cidr := range w.cidrs {
		if cidr.Contains(ip) {
			return true
		}
	}

	return false
}

// LoadFromFile loads whitelist from a file
func (w *Whitelist) LoadFromFile(path string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.Contains(line, "/") {
			// CIDR notation
			_, ipNet, err := net.ParseCIDR(line)
			if err == nil {
				w.cidrs = append(w.cidrs, ipNet)
			}
		} else {
			// Single IP
			w.allowedIPs[line] = true
		}
	}

	return scanner.Err()
}

// SaveToFile saves whitelist to a file
func (w *Whitelist) SaveToFile(path string) error {
	w.mu.RLock()
	defer w.mu.RUnlock()

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	for ip := range w.allowedIPs {
		file.WriteString(ip + "\n")
	}

	for _, cidr := range w.cidrs {
		file.WriteString(cidr.String() + "\n")
	}

	return nil
}

// Clear clears the whitelist
func (w *Whitelist) Clear() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.allowedIPs = make(map[string]bool)
	w.cidrs = make([]*net.IPNet, 0)
}

// Size returns the number of whitelisted entries
func (w *Whitelist) Size() int {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return len(w.allowedIPs) + len(w.cidrs)
}
