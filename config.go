package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config represents the shell configuration
type Config struct {
	Prompt     string            `json:"prompt"`
	History    HistoryConfig     `json:"history"`
	Aliases    map[string]string `json:"aliases"`
	Colors     ColorConfig       `json:"colors"`
	Completion CompletionConfig  `json:"completion"`
	Path       string            `json:"config_path"`
}

// HistoryConfig contains history-related settings
type HistoryConfig struct {
	Enabled     bool   `json:"enabled"`
	MaxEntries  int    `json:"max_entries"`
	SaveOnExit  bool   `json:"save_on_exit"`
	HistoryFile string `json:"history_file"`
}

// ColorConfig contains color settings for the shell
type ColorConfig struct {
	Prompt    string `json:"prompt"`
	Error     string `json:"error"`
	Success   string `json:"success"`
	Directory string `json:"directory"`
	Command   string `json:"command"`
}

// CompletionConfig contains tab completion settings
type CompletionConfig struct {
	Enabled        bool `json:"enabled"`
	CaseSensitive  bool `json:"case_sensitive"`
	MaxSuggestions int  `json:"max_suggestions"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}

	return &Config{
		Prompt: "$ ",
		History: HistoryConfig{
			Enabled:     true,
			MaxEntries:  1000,
			SaveOnExit:  true,
			HistoryFile: filepath.Join(homeDir, ".minishell_history"),
		},
		Aliases: map[string]string{
			"ll":  "ls -la",
			"la":  "ls -A",
			"l":   "ls -CF",
			"..":  "cd ..",
			"...": "cd ../..",
		},
		Colors: ColorConfig{
			Prompt:    "\033[32m",
			Error:     "\033[31m",
			Success:   "\033[32m",
			Directory: "\033[34m",
			Command:   "\033[33m",
		},
		Completion: CompletionConfig{
			Enabled:        true,
			CaseSensitive:  false,
			MaxSuggestions: 10,
		},
		Path: filepath.Join(homeDir, ".minishell_config.json"),
	}
}

// LoadConfig loads configuration from file or creates default
func LoadConfig() *Config {
	config := DefaultConfig()

	if err := config.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load config: %v\n", err)
		fmt.Fprintf(os.Stderr, "Using default configuration\n")
	}

	return config
}

// Load reads configuration from file
func (c *Config) Load() error {
	file, err := os.Open(c.Path)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	return decoder.Decode(c)
}

// Save writes configuration to file
func (c *Config) Save() error {
	dir := filepath.Dir(c.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %v", err)
	}

	file, err := os.Create(c.Path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(c)
}

// GetAlias returns the command for a given alias
func (c *Config) GetAlias(alias string) (string, bool) {
	cmd, exists := c.Aliases[alias]
	return cmd, exists
}

// SetAlias sets a new alias
func (c *Config) SetAlias(alias, command string) {
	c.Aliases[alias] = command
}

// RemoveAlias removes an alias
func (c *Config) RemoveAlias(alias string) bool {
	if _, exists := c.Aliases[alias]; exists {
		delete(c.Aliases, alias)
		return true
	}
	return false
}

// ListAliases returns all aliases
func (c *Config) ListAliases() map[string]string {
	result := make(map[string]string)
	for k, v := range c.Aliases {
		result[k] = v
	}
	return result
}

// GetPrompt returns the formatted prompt
func (c *Config) GetPrompt(currentDir string) string {
	if c.Colors.Prompt == "" {
		return fmt.Sprintf("[%s] %s", currentDir, c.Prompt)
	}

	dirColor := c.Colors.Directory
	promptColor := c.Colors.Prompt
	resetColor := "\033[0m"

	return fmt.Sprintf("%s[%s]%s %s%s", dirColor, currentDir, resetColor, promptColor, c.Prompt)
}

// GetColoredText returns colored text
func (c *Config) GetColoredText(text, colorType string) string {
	if colorType == "" {
		return text
	}

	var color string
	switch colorType {
	case "error":
		color = c.Colors.Error
	case "success":
		color = c.Colors.Success
	case "command":
		color = c.Colors.Command
	default:
		return text
	}

	if color == "" {
		return text
	}

	resetColor := "\033[0m"
	return color + text + resetColor
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.History.MaxEntries <= 0 {
		return fmt.Errorf("history max entries must be positive")
	}

	if c.Completion.MaxSuggestions <= 0 {
		return fmt.Errorf("completion max suggestions must be positive")
	}

	return nil
}

// Merge merges another configuration into this one
func (c *Config) Merge(other *Config) {
	if other.Prompt != "" {
		c.Prompt = other.Prompt
	}

	if other.History.Enabled != c.History.Enabled {
		c.History.Enabled = other.History.Enabled
	}

	if other.History.MaxEntries > 0 {
		c.History.MaxEntries = other.History.MaxEntries
	}

	if other.History.SaveOnExit != c.History.SaveOnExit {
		c.History.SaveOnExit = other.History.SaveOnExit
	}

	if other.History.HistoryFile != "" {
		c.History.HistoryFile = other.History.HistoryFile
	}

	for k, v := range other.Aliases {
		c.Aliases[k] = v
	}

	if other.Colors.Prompt != "" {
		c.Colors.Prompt = other.Colors.Prompt
	}
	if other.Colors.Error != "" {
		c.Colors.Error = other.Colors.Error
	}
	if other.Colors.Success != "" {
		c.Colors.Success = other.Colors.Success
	}
	if other.Colors.Directory != "" {
		c.Colors.Directory = other.Colors.Directory
	}
	if other.Colors.Command != "" {
		c.Colors.Command = other.Colors.Command
	}

	if other.Completion.Enabled != c.Completion.Enabled {
		c.Completion.Enabled = other.Completion.Enabled
	}
	if other.Completion.CaseSensitive != c.Completion.CaseSensitive {
		c.Completion.CaseSensitive = other.Completion.CaseSensitive
	}
	if other.Completion.MaxSuggestions > 0 {
		c.Completion.MaxSuggestions = other.Completion.MaxSuggestions
	}
}

// Export exports configuration to environment variables
func (c *Config) Export() {
	for alias, command := range c.Aliases {
		envVar := "MINISHELL_ALIAS_" + strings.ToUpper(alias)
		os.Setenv(envVar, command)
	}

	os.Setenv("MINISHELL_PROMPT", c.Prompt)
	os.Setenv("MINISHELL_HISTORY_ENABLED", fmt.Sprintf("%t", c.History.Enabled))
	os.Setenv("MINISHELL_HISTORY_MAX", fmt.Sprintf("%d", c.History.MaxEntries))
	os.Setenv("MINISHELL_COMPLETION_ENABLED", fmt.Sprintf("%t", c.Completion.Enabled))
}

// Import imports configuration from environment variables
func (c *Config) Import() {
	for alias := range c.Aliases {
		envVar := "MINISHELL_ALIAS_" + strings.ToUpper(alias)
		if value := os.Getenv(envVar); value != "" {
			c.Aliases[alias] = value
		}
	}

	if prompt := os.Getenv("MINISHELL_PROMPT"); prompt != "" {
		c.Prompt = prompt
	}

	if historyEnabled := os.Getenv("MINISHELL_HISTORY_ENABLED"); historyEnabled != "" {
		c.History.Enabled = historyEnabled == "true"
	}

	if historyMax := os.Getenv("MINISHELL_HISTORY_MAX"); historyMax != "" {
		if max, err := fmt.Sscanf(historyMax, "%d", &c.History.MaxEntries); err == nil && max > 0 {
			c.History.MaxEntries = max
		}
	}

	if completionEnabled := os.Getenv("MINISHELL_COMPLETION_ENABLED"); completionEnabled != "" {
		c.Completion.Enabled = completionEnabled == "true"
	}
}
