package services

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"mcp/internal/distro"
	"mcp/internal/installer"
)

// CacheSettings is the part of a cache's configuration the panel lets a person change. Values are strings so that a
// directive the program wrote itself (for example "maxmemory 256mb") is shown exactly as it is in the file.
type CacheSettings struct {
	Key        string `json:"key"`
	Unit       string `json:"unit"`
	ConfigFile string `json:"config_file"`
	Port       string `json:"port"`
	Bind       string `json:"bind"`
	Memory     string `json:"memory"`
}

// ValidCacheKey reports whether key is one of the caches with a settings page.
func ValidCacheKey(key string) error {
	if key != "redis" && key != "memcached" {
		return fmt.Errorf("%q has no cache settings", key)
	}
	return nil
}

var (
	portRe   = regexp.MustCompile(`^[0-9]{1,5}$`)
	bindRe   = regexp.MustCompile(`^[A-Za-z0-9._:\-]+$`)
	memoryRe = regexp.MustCompile(`^[0-9]{1,6}(?:[mkgtbMKGTB]{1,2})?$`)
)

// CheckCacheValues refuses anything that could turn a config line into another directive or a shell command.
func CheckCacheValues(s CacheSettings) error {
	if err := ValidCacheKey(s.Key); err != nil {
		return err
	}
	if !portRe.MatchString(s.Port) {
		return fmt.Errorf("port must be a number")
	}
	n, err := strconv.Atoi(s.Port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	if s.Bind == "" || !bindRe.MatchString(s.Bind) {
		return fmt.Errorf("listen address must be an address or a host name")
	}
	if !memoryRe.MatchString(s.Memory) {
		return fmt.Errorf("memory must be a number, optionally followed by a unit")
	}
	return nil
}

func cacheConfigFile(key string) string {
	if key == "redis" {
		for _, p := range []string{"/etc/redis/redis.conf", "/etc/redis.conf"} {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
		return "/etc/redis/redis.conf"
	}
	return "/etc/memcached.conf"
}

func cacheUnit(key string) string {
	if key == "redis" {
		return distro.RedisService() + ".service"
	}
	return distro.MemcachedService() + ".service"
}

// CacheInfo reads the current values of the directives the panel offers. A missing directive leaves the field empty,
// which means the program's own default is in use.
func CacheInfo(key string) (CacheSettings, error) {
	if err := ValidCacheKey(key); err != nil {
		return CacheSettings{}, err
	}
	s := CacheSettings{Key: key, Unit: cacheUnit(key), ConfigFile: cacheConfigFile(key)}
	b, err := os.ReadFile(s.ConfigFile)
	if err != nil {
		return s, fmt.Errorf("cannot read %s: %w", s.ConfigFile, err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(strings.TrimSpace(line))
		if len(f) < 2 || strings.HasPrefix(f[0], "#") {
			continue
		}
		if key == "redis" {
			switch f[0] {
			case "port":
				s.Port = f[1]
			case "bind":
				s.Bind = f[1]
			case "maxmemory":
				s.Memory = f[1]
			}
		} else {
			switch f[0] {
			case "-p":
				s.Port = f[1]
			case "-l":
				s.Bind = f[1]
			case "-m":
				s.Memory = f[1]
			}
		}
	}
	return s, nil
}

// CachePlan writes the three directives and restarts the service. Each value was checked before it reached a shell.
func CachePlan(s CacheSettings) (installer.Plan, error) {
	if err := CheckCacheValues(s); err != nil {
		return nil, err
	}
	file := cacheConfigFile(s.Key)
	var lines []string
	if s.Key == "redis" {
		lines = []string{
			fmt.Sprintf("port %s", s.Port),
			fmt.Sprintf("bind %s", s.Bind),
			fmt.Sprintf("maxmemory %s", s.Memory),
		}
	} else {
		lines = []string{
			fmt.Sprintf("-p %s", s.Port),
			fmt.Sprintf("-l %s", s.Bind),
			fmt.Sprintf("-m %s", s.Memory),
		}
	}
	acts := []installer.Action{}
	for _, l := range lines {
		name := strings.Fields(l)[0]
		name = regexp.MustCompile(`[][\\^$.|?*+(){}]`).ReplaceAllString(name, `\$0`)
		acts = append(acts, installer.Run("sh", "-c",
			fmt.Sprintf("grep -q '^%s ' %s && sed -i 's|^%s .*|%s|' %s || printf '%%s\\n' '%s' >> %s",
				name, file, name, l, file, l, file)))
	}
	acts = append(acts, installer.Run("systemctl", "restart", cacheUnit(s.Key)))
	return installer.Plan{{Name: "settings " + s.Key, Actions: acts}}, nil
}
