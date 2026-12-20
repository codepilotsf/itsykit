package host

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
)

type Config struct {
	Indexing     map[string]string `json:"indexing,omitempty"`
	Downloads    map[string]string `json:"downloads,omitempty"`
	Content      map[string]string `json:"content,omitempty"`
	Listen       string            `json:"listen"`
	Sites        map[string]string `json:"sites"`
	Revision     string            `json:"revision,omitempty"`
	TLS          *TLSConfig        `json:"tls,omitempty"`
	Redirects    map[string]string `json:"redirects,omitempty"`
	SiteBranches map[string]string `json:"site_branches,omitempty"`
	SiteEnvs     map[string]string `json:"site_envs,omitempty"`
	Commits      map[string]string `json:"commits,omitempty"`

	indexingWarnings map[string][]string
}

func (c Config) EnvForSite(name string) string {
	if name != "" && c.SiteEnvs[name] != "" {
		return c.SiteEnvs[name]
	}
	return "production"
}

func (c Config) EnvFor(host, root, contentPath string) string {
	if contentPath != "" {
		name := filepath.Base(filepath.Dir(filepath.Dir(contentPath)))
		if env := c.SiteEnvs[name]; env != "" {
			return env
		}
	}
	if filepath.Base(filepath.Dir(root)) == "releases" {
		name := filepath.Base(filepath.Dir(filepath.Dir(root)))
		if env := c.SiteEnvs[name]; env != "" {
			return env
		}
	}
	if env := c.SiteEnvs[host]; env != "" {
		return env
	}
	return "production"
}

func readConfig(configPath string) (Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, err
	}
	var config Config
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return config, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return config, fmt.Errorf("server config must contain one JSON object")
	}
	address, port, err := net.SplitHostPort(config.Listen)
	portNumber, portErr := strconv.Atoi(port)
	if err != nil || portErr != nil || portNumber < 1 || portNumber > 65535 || (address != "" && net.ParseIP(address) == nil) {
		return config, fmt.Errorf("server listen must be an IP address (or empty wildcard) and numeric port 1-65535")
	}
	if err := validateTLS(config); err != nil {
		return config, err
	}
	for from, to := range config.Redirects {
		if !ValidDomain(from) || !ValidDomain(to) || from == to || config.Sites[from] == "" || config.Sites[to] == "" || config.Redirects[to] != "" {
			return config, fmt.Errorf("invalid host redirect %s to %s: use distinct registered domains and a destination without a redirect", from, to)
		}
	}
	if err := validateIndexing(config); err != nil {
		return config, err
	}
	return config, nil
}
