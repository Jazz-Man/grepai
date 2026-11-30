package config

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// parseConfig decodes a config file. Besides the config it returns every
// unknown option found in the file; an error means the file could not be
// decoded at all.
func parseConfig(data []byte) (*Config, []string, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	cfg := &Config{}
	if err := doc.Decode(cfg); err != nil {
		return nil, nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return cfg, unknownOptions(&doc, reflect.TypeFor[Config](), ""), nil
}

// unknownOptions reports every mapping key below n that no field of t
// declares. yaml.v3 ignores such keys when decoding, so a misspelled option
// used to be accepted without a word - and was dropped the next time the
// config was saved. prefix is the dotted path of the option being walked
// ("watch", "search.boost.penalties[0]").
func unknownOptions(n *yaml.Node, t reflect.Type, prefix string) []string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}

	var problems []string

	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) > 0 {
			problems = unknownOptions(n.Content[0], t, prefix)
		}
	case yaml.SequenceNode:
		if t.Kind() == reflect.Slice {
			for i, item := range n.Content {
				problems = append(problems, unknownOptions(item, t.Elem(), fmt.Sprintf("%s[%d]", prefix, i))...)
			}
		}
	case yaml.MappingNode:
		if t.Kind() != reflect.Struct {
			break
		}

		fields := yamlFields(t)

		for i := 0; i+1 < len(n.Content); i += 2 {
			key, value := n.Content[i], n.Content[i+1]
			if isMergeKey(key) {
				// "<<: *anchor" copies the keys of another mapping into this one.
				problems = append(problems, unknownOptions(value, t, prefix)...)

				continue
			}

			path := key.Value
			if prefix != "" {
				path = prefix + "." + path
			}

			field, known := fields[key.Value]
			if !known {
				problems = append(problems, path+" is not a known option (misspelled, or written by a newer grepai version)")

				continue
			}

			problems = append(problems, unknownOptions(value, field.Type, path)...)
		}
	default:
		// The other kinds are not checked here.
	}

	return problems
}

// isMergeKey mirrors the key yaml.v3 resolves a merge from.
func isMergeKey(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Value == "<<" && (n.Tag == "" || n.Tag == "!" || n.Tag == "!!merge")
}

// yamlFields maps the yaml key of every field yaml.v3 can decode into.
func yamlFields(t reflect.Type) map[string]reflect.StructField {
	fields := make(map[string]reflect.StructField, t.NumField())
	for field := range t.Fields() {
		if field.PkgPath != "" {
			continue // unexported
		}

		name, _, _ := strings.Cut(field.Tag.Get("yaml"), ",")
		if name == "-" {
			continue
		}

		if name == "" {
			name = strings.ToLower(field.Name)
		}

		fields[name] = field
	}

	return fields
}

// validate reports every option whose value the program cannot use as
// written. Each rule mirrors what the option's consumer does with a value it
// does not know: fail later, fall back to another behavior, or ignore it.
func (c *Config) validate() []string {
	var problems []string

	problems = oneOf(problems, "embedder.provider", c.Embedder.Provider,
		"ollama", "lmstudio", "openai", "synthetic", "openrouter", "requesty") // embedder.NewFromConfig
	problems = oneOf(problems, "store.backend", c.Store.Backend,
		"gob", "postgres", "qdrant") // the store switches of watch, search, status and mcp-serve
	problems = oneOf(problems, "chunking.strategy", c.Chunking.Strategy,
		"fixed", "ast") // indexer.NewFileChunker falls back to fixed
	problems = oneOf(problems, "framework_processing.mode", c.Framework.Mode,
		"auto", "require", "off") // framework.ProcessorRegistry treats any other mode as auto

	// indexer.Scanner.WithCustomExtensions drops entries without a leading dot.
	for i, ext := range c.Chunking.CustomExtensions {
		ext = strings.TrimSpace(ext)
		if ext == "" || !strings.HasPrefix(ext, ".") {
			problems = append(problems, fmt.Sprintf("chunking.custom_extensions[%d] must start with a dot (\".tengo\"), got %q", i, c.Chunking.CustomExtensions[i]))
		}
	}
	// Trace compares an entry with strings.ToLower(filepath.Ext(path)).
	for i, lang := range c.Trace.EnabledLanguages {
		stem := strings.ToLower(strings.TrimLeft(strings.TrimSpace(lang), "."))
		if stem == "" || lang != "."+stem {
			problems = append(problems, fmt.Sprintf("trace.enabled_languages[%d] must be a lowercase extension with a leading dot (\".go\"), got %q", i, lang))
		}
	}

	problems = append(problems, watchProblems(c.Watch)...)
	if c.RPG.Enabled {
		problems = append(problems, rpgProblems(c.RPG)...)
	}

	return problems
}

// oneOf reports key when value is set to something the program does not
// know. An empty value means "not set" and keeps the default.
func oneOf(problems []string, key, value string, allowed ...string) []string {
	if value != "" && !slices.Contains(allowed, value) {
		return append(problems, fmt.Sprintf("%s must be one of: %s; got %q", key, strings.Join(allowed, ", "), value))
	}

	return problems
}

// problemsError lists every problem of one config file on its own line.
func problemsError(configPath string, problems []string) error {
	return errors.New("invalid configuration (" + configPath + "):\n  - " + strings.Join(problems, "\n  - "))
}
