package application

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ListenAddr      string
	NATAddr         string
	AdminAddr       string
	AdminToken      string
	PSK             string
	PeerID          string
	LocalID         string
	MaxHalfOpen     int
	ReplayWindow    uint64
	RekeyAfter      time.Duration
	AddressPool     string
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
}

func DefaultConfig() Config {
	return Config{ListenAddr: ":18335", NATAddr: ":4500", AdminAddr: ":19035", AdminToken: "ike-dev-token", PSK: "change-me-strong-psk", PeerID: "peer-simulator", LocalID: "gateway", MaxHalfOpen: 128, ReplayWindow: 64, RekeyAfter: 30 * time.Minute, AddressPool: "10.77.0.0/24", RequestTimeout: 10 * time.Second, ShutdownTimeout: 8 * time.Second}
}
func Load(path string) (Config, error) {
	c := DefaultConfig()
	if path != "" {
		f, e := os.Open(path)
		if e != nil {
			return c, fmt.Errorf("open config: %w", e)
		}
		defer f.Close()
		s := bufio.NewScanner(f)
		for s.Scan() {
			line := strings.TrimSpace(strings.SplitN(s.Text(), "#", 2)[0])
			if line == "" || !strings.Contains(line, ":") {
				continue
			}
			p := strings.SplitN(line, ":", 2)
			if e := apply(&c, strings.TrimSpace(p[0]), strings.Trim(strings.TrimSpace(p[1]), "\"'")); e != nil {
				return c, e
			}
		}
		if e := s.Err(); e != nil {
			return c, e
		}
	}
	for _, x := range []struct{ env, key string }{{"IKE_LISTEN_ADDR", "listen_addr"}, {"IKE_NAT_ADDR", "nat_addr"}, {"IKE_ADMIN_ADDR", "admin_addr"}, {"IKE_ADMIN_TOKEN", "admin_token"}, {"IKE_PSK", "psk"}, {"IKE_REKEY_AFTER", "rekey_after"}} {
		if v, ok := os.LookupEnv(x.env); ok {
			if e := apply(&c, x.key, v); e != nil {
				return c, e
			}
		}
	}
	return c, nil
}
func apply(c *Config, k, v string) error {
	switch k {
	case "listen_addr":
		c.ListenAddr = v
	case "nat_addr":
		c.NATAddr = v
	case "admin_addr":
		c.AdminAddr = v
	case "admin_token":
		c.AdminToken = v
	case "psk":
		c.PSK = v
	case "peer_id":
		c.PeerID = v
	case "local_id":
		c.LocalID = v
	case "max_half_open":
		n, e := strconv.Atoi(v)
		if e != nil {
			return e
		}
		c.MaxHalfOpen = n
	case "replay_window":
		n, e := strconv.ParseUint(v, 10, 64)
		if e != nil {
			return e
		}
		c.ReplayWindow = n
	case "rekey_after":
		d, e := time.ParseDuration(v)
		if e != nil {
			return e
		}
		c.RekeyAfter = d
	case "address_pool":
		c.AddressPool = v
	case "request_timeout":
		d, e := time.ParseDuration(v)
		if e != nil {
			return e
		}
		c.RequestTimeout = d
	case "shutdown_timeout":
		d, e := time.ParseDuration(v)
		if e != nil {
			return e
		}
		c.ShutdownTimeout = d
	}
	return nil
}
func (c Config) Validate() error {
	if c.PSK == "" || len(c.PSK) < 8 {
		return fmt.Errorf("psk must be at least 8 chars")
	}
	if c.MaxHalfOpen < 1 || c.ReplayWindow < 8 {
		return fmt.Errorf("invalid limits")
	}
	return nil
}
