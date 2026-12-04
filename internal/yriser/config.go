package yriser

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

type TagRule struct {
	Key           string
	AllowedValues []string
	Flexible      bool
}

type Config struct {
	Rules []TagRule
}

var configValuePattern = regexp.MustCompile(`"(?:\\.|[^"\\])*"|\S+`)

func ParseConfig(reader io.Reader) (Config, error) {
	const (
		readKeys = iota
		readValues
	)

	state := -1
	keys := []string{}
	valueLines := []string{}
	scanner := bufio.NewScanner(reader)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		switch line {
		case "## TAG KEY":
			if state != -1 {
				return Config{}, fmt.Errorf("ligne %d : section TAG KEY inattendue", lineNumber)
			}
			state = readKeys
			continue
		case "## TAG VALUE":
			if state != readKeys {
				return Config{}, fmt.Errorf("ligne %d : section TAG VALUE inattendue", lineNumber)
			}
			state = readValues
			continue
		case "## END":
			if state != readValues {
				return Config{}, fmt.Errorf("ligne %d : section END inattendue", lineNumber)
			}
			state = -1
			continue
		}
		if line == "" || strings.HasPrefix(line, "#") || state == -1 {
			continue
		}
		if state == readKeys {
			keys = append(keys, line)
		} else {
			valueLines = append(valueLines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return Config{}, fmt.Errorf("lecture de la configuration : %w", err)
	}
	if len(keys) == 0 {
		return Config{}, fmt.Errorf("aucune clé de tag configurée")
	}
	if len(keys) != len(valueLines) {
		return Config{}, fmt.Errorf("%d clés configurées mais %d listes de valeurs", len(keys), len(valueLines))
	}

	config := Config{Rules: make([]TagRule, 0, len(keys))}
	seen := make(map[string]bool, len(keys))
	for index, key := range keys {
		if seen[key] {
			return Config{}, fmt.Errorf("clé de tag dupliquée : %q", key)
		}
		seen[key] = true
		values, flexible, err := parseAllowedValues(valueLines[index])
		if err != nil {
			return Config{}, fmt.Errorf("valeurs pour %q : %w", key, err)
		}
		config.Rules = append(config.Rules, TagRule{Key: key, AllowedValues: values, Flexible: flexible})
	}
	return config, nil
}

func parseAllowedValues(line string) ([]string, bool, error) {
	line = strings.TrimSpace(line)
	if line == "()" {
		return nil, true, nil
	}
	if len(line) < 2 || line[0] != '(' || line[len(line)-1] != ')' {
		return nil, false, fmt.Errorf("format attendu : (\"valeur\" ...) ou ()")
	}
	content := strings.TrimSpace(line[1 : len(line)-1])
	if content == "" {
		return nil, true, nil
	}

	tokens := configValuePattern.FindAllString(content, -1)
	values := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if strings.HasPrefix(token, `"`) {
			value, err := strconv.Unquote(token)
			if err != nil {
				return nil, false, fmt.Errorf("valeur citée invalide %s : %w", token, err)
			}
			values = append(values, value)
		} else {
			values = append(values, token)
		}
	}
	return values, false, nil
}
