package file

import (
	"bufio"
	"errors"
	"os"
	"strings"
)

// ReadOSRelease reads /etc/os-release, falling back to /usr/lib/os-release.
func ReadOSRelease() (map[string]string, error) {
	osrelease, err := readEnvFile("/etc/os-release")
	if err != nil {
		osrelease, err = readEnvFile("/usr/lib/os-release")
	}
	return osrelease, err
}

func readEnvFile(filename string) (map[string]string, error) {
	values := make(map[string]string)

	f, err := os.Open(filename)
	if err != nil {
		return values, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if key, value, err := parseEnvLine(scanner.Text()); err == nil {
			values[key] = value
		}
	}
	return values, scanner.Err()
}

func parseEnvLine(line string) (string, string, error) {
	if len(line) == 0 || line[0] == '#' {
		return "", "", errors.New("skipping")
	}

	key, value, found := strings.Cut(line, "=")
	if !found {
		return "", "", errors.New("can not extract key=value")
	}
	key = strings.Trim(key, " ")
	value = strings.Trim(value, " ")

	// Handle double quotes
	if strings.Contains(value, `"`) {
		first := string(value[0:1])
		last := string(value[len(value)-1:])

		if first == last && strings.ContainsAny(first, `"'`) {
			value = strings.TrimPrefix(value, `'`)
			value = strings.TrimPrefix(value, `"`)
			value = strings.TrimSuffix(value, `'`)
			value = strings.TrimSuffix(value, `"`)
		}
	}
	key = strings.ReplaceAll(key, "\t", "")

	// expand anything else that could be escaped
	value = strings.ReplaceAll(value, `\"`, `"`)
	value = strings.ReplaceAll(value, `\$`, `$`)
	value = strings.ReplaceAll(value, `\\`, `\`)
	value = strings.ReplaceAll(value, "\\`", "`")
	return key, value, nil
}
