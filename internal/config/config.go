package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                 string
	DataDir              string
	JWTSecret            string
	AdminDefaultUsername string
	AdminDefaultPassword string
	LogRetentionDays     int
	NodeName             string
	ServerID             string
	DiscoveryEnabled     bool
	DiscoveryUDPPort     int
	MDNSHost             string
	MDNSIfaces           []string
	MQTTEnabled          bool
	MQTTPort             int
	MQTTTLSPort          int
	MQTTAdminUsername    string
	MQTTAdminPassword    string
	MQTTBrokerURL        string
	ActivityStorageMode  string
	ActivityFlushIntervalSec int
	ActivityBatchSize    int
	ActivityBufferCapacity int
	ActivityRetentionDays int
	AuditRetentionDays   int
	CloudURL             string
	CloudTunnelURL       string
	CloudNodeToken                string
	CloudDisabled                 bool
	StartupControllerWaitTimeoutSec int
}

func Load() *Config {
	baseDir := resolveBaseDir()
	loadEnvFile(baseDir)

	port := getEnv("PORT", "8080")
	dataDir := resolveDataDir(baseDir, strings.TrimSpace(os.Getenv("DATA_DIR")))
	jwtSecret := getEnv("JWT_SECRET", "node-secret-change-in-production-random-key-123456")
	adminUser := strings.ToLower(strings.TrimSpace(getEnv("ADMIN_DEFAULT_USERNAME", "admin")))
	if adminUser == "" {
		adminUser = "admin"
	}
	adminPass := getEnv("ADMIN_DEFAULT_PASSWORD", "Admin@123")

	retentionDays, err := strconv.Atoi(getEnv("LOG_RETENTION_DAYS", "30"))
	if err != nil || retentionDays <= 0 {
		retentionDays = 30
	}

	udpPort, err := strconv.Atoi(getEnv("DISCOVERY_PORT", "41235"))
	if err != nil || udpPort <= 0 {
		udpPort = 41235
	}

	discoveryEnabled := getEnv("DISCOVERY_ENABLED", "true") != "false"
	mdnsHost := parseMDNSHost()
	mdnsIfaces := parseCSVEnv("MDNS_IFACES")

	mqttEnabled := getEnv("MQTT_ENABLED", "true") != "false"
	mqttPort, err := strconv.Atoi(getEnv("MQTT_PORT", "1883"))
	if err != nil || mqttPort <= 0 {
		mqttPort = 1883
	}
	mqttTLSPort, err := strconv.Atoi(getEnv("MQTT_TLS_PORT", "8883"))
	if err != nil || mqttTLSPort <= 0 {
		mqttTLSPort = 8883
	}

	mqttAdminUser := getEnv("MQTT_ADMIN_USERNAME", "admin")
	mqttAdminPass := getEnv("MQTT_ADMIN_PASSWORD", "admin123")
	mqttBrokerURL := strings.TrimSpace(os.Getenv("MQTT_BROKER_URL"))

	nodeName := strings.TrimSpace(os.Getenv("NODE_NAME"))
	if nodeName == "" {
		host, _ := os.Hostname()
		if host != "" {
			nodeName = fmt.Sprintf("Automation Engine (%s)", host)
		} else {
			nodeName = "Automation Engine"
		}
	}

	serverID := strings.TrimSpace(os.Getenv("SERVER_ID"))
	if serverID == "" {
		host, _ := os.Hostname()
		if host != "" {
			serverID = fmt.Sprintf("node-%s", host)
		} else {
			serverID = "node-local"
		}
	}

	activityMode := strings.ToLower(strings.TrimSpace(getEnv("ACTIVITY_STORAGE_MODE", "buffered")))
	if activityMode != "direct" {
		activityMode = "buffered"
	}

	activityFlushSec, err := strconv.Atoi(getEnv("ACTIVITY_FLUSH_INTERVAL_SEC", "2"))
	if err != nil || activityFlushSec <= 0 {
		activityFlushSec = 2
	}

	activityBatchSize, err := strconv.Atoi(getEnv("ACTIVITY_BATCH_SIZE", "20"))
	if err != nil || activityBatchSize <= 0 {
		activityBatchSize = 20
	}

	activityCapacity, err := strconv.Atoi(getEnv("ACTIVITY_BUFFER_CAPACITY", "1000"))
	if err != nil || activityCapacity <= 0 {
		activityCapacity = 1000
	}

	activityRetention, err := strconv.Atoi(getEnv("ACTIVITY_RETENTION_DAYS", "30"))
	if err != nil || activityRetention <= 0 {
		activityRetention = 30
	}

	auditRetention := 30
	if raw := strings.TrimSpace(os.Getenv("AUDIT_RETENTION_DAYS")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 0 {
			auditRetention = parsed
		}
	}

	startupCtrlWaitSec := 180
	if raw := strings.TrimSpace(os.Getenv("STARTUP_CONTROLLER_WAIT_TIMEOUT_SEC")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 0 {
			startupCtrlWaitSec = parsed
		}
	}

	rawCloudURL, hasCloudURL := os.LookupEnv("CLOUD_URL")
	cloudURL := strings.TrimSpace(rawCloudURL)
	if cloudURL == "" {
		cloudURL = strings.TrimSpace(getEnv("CLOUD_TUNNEL_URL", ""))
	}
	cloudDisabled := hasCloudURL && strings.TrimSpace(rawCloudURL) == "" && cloudURL == ""

	return &Config{
		Port:                 port,
		DataDir:              dataDir,
		JWTSecret:            jwtSecret,
		AdminDefaultUsername: adminUser,
		AdminDefaultPassword: adminPass,
		LogRetentionDays:     retentionDays,
		NodeName:             nodeName,
		ServerID:             serverID,
		DiscoveryEnabled:     discoveryEnabled,
		DiscoveryUDPPort:     udpPort,
		MDNSHost:             mdnsHost,
		MDNSIfaces:           mdnsIfaces,
		MQTTEnabled:          mqttEnabled,
		MQTTPort:             mqttPort,
		MQTTTLSPort:          mqttTLSPort,
		MQTTAdminUsername:    mqttAdminUser,
		MQTTAdminPassword:    mqttAdminPass,
		MQTTBrokerURL:        mqttBrokerURL,
		ActivityStorageMode:  activityMode,
		ActivityFlushIntervalSec: activityFlushSec,
		ActivityBatchSize:    activityBatchSize,
		ActivityBufferCapacity: activityCapacity,
		ActivityRetentionDays: activityRetention,
		AuditRetentionDays:   auditRetention,
		CloudURL:             cloudURL,
		CloudTunnelURL:       cloudURL,
		CloudNodeToken:       strings.TrimSpace(getEnv("CLOUD_NODE_TOKEN", "")),
		CloudDisabled:        cloudDisabled,
		StartupControllerWaitTimeoutSec: startupCtrlWaitSec,
	}
}

func (c *Config) HTTPPortInt() int {
	p, err := strconv.Atoi(c.Port)
	if err != nil || p <= 0 {
		return 8080
	}
	return p
}

func (c *Config) DBPath() string {
	return filepath.Join(c.DataDir, "node.db")
}

func (c *Config) LogDir() string {
	return filepath.Join(c.DataDir, "logs")
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func parseMDNSHost() string {
	raw, ok := os.LookupEnv("MDNS_HOST")
	if !ok {
		return "ae"
	}
	host := strings.TrimSpace(raw)
	if host == "" || strings.EqualFold(host, "auto") {
		return ""
	}
	host = strings.TrimSuffix(host, ".")
	host = strings.TrimSuffix(host, ".local")
	return host
}

func resolveBaseDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if strings.Contains(exe, "go-build") {
		if cwd, err := os.Getwd(); err == nil {
			return cwd
		}
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

func loadEnvFile(baseDir string) {
	if baseDir != "" {
		exeEnv := filepath.Join(baseDir, ".env")
		if _, err := os.Stat(exeEnv); err == nil {
			_ = godotenv.Load(exeEnv)
			return
		}
	}
	_ = godotenv.Load()
}

func resolveDataDir(baseDir, raw string) string {
	if raw == "" {
		raw = "data"
	}
	if filepath.IsAbs(raw) || baseDir == "" {
		return raw
	}
	return filepath.Join(baseDir, raw)
}

func parseCSVEnv(key string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
