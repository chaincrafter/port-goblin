package ports

var labels = map[int]string{
	22:    "ssh",
	53:    "dns",
	80:    "http",
	443:   "https",
	445:   "smb",
	5432:  "postgresql",
	6379:  "redis",
	8123:  "home-assistant",
	11434: "ollama",
}

func Label(port int) string {
	return labels[port]
}
