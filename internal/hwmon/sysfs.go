package hwmon

import (
	"os"
	"strconv"
	"strings"
)

// readFileInt reads a sysfs file and parses its content as an integer.
func readFileInt(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

// readFileString reads a sysfs file and returns its trimmed content.
func readFileString(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}
