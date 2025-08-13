package main

import (
	"fmt"
	"os"
	"strings"
)

// Command represents a parsed command with its arguments and redirections
type Command struct {
	Name         string
	Args         []string
	Stdin        *os.File
	Stdout       *os.File
	Stderr       *os.File
	Background   bool
	Redirections []Redirection
}

// Redirection represents input/output redirection
type Redirection struct {
	Type     string
	Filename string
	FD       int
}

// Pipeline represents a series of commands connected by pipes
type Pipeline struct {
	Commands []Command
	Operator string
}

// Parser handles command line parsing
type Parser struct {
	shell *Shell
}

// NewParser creates a new parser instance
func NewParser(shell *Shell) *Parser {
	return &Parser{shell: shell}
}

// ParseInput parses the complete input string into pipelines
func (p *Parser) ParseInput(input string) ([]Pipeline, error) {
	conditionalParts := p.splitConditionals(input)

	var pipelines []Pipeline
	for _, part := range conditionalParts {
		if strings.TrimSpace(part) == "" {
			continue
		}

		pipeline, err := p.parsePipeline(part)
		if err != nil {
			return nil, err
		}

		pipelines = append(pipelines, pipeline)
	}

	return pipelines, nil
}

// splitConditionals splits input by && and || operators
func (p *Parser) splitConditionals(input string) []string {
	parts := strings.Split(input, "&&")
	var result []string

	for _, part := range parts {
		orParts := strings.Split(part, "||")
		result = append(result, orParts...)
	}

	return result
}

// parsePipeline parses a single pipeline string
func (p *Parser) parsePipeline(input string) (Pipeline, error) {
	pipeParts := strings.Split(input, "|")

	var commands []Command
	for _, part := range pipeParts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		cmd, err := p.parseCommand(part)
		if err != nil {
			return Pipeline{}, err
		}

		commands = append(commands, cmd)
	}

	return Pipeline{
		Commands: commands,
		Operator: "|",
	}, nil
}

// parseCommand parses a single command string
func (p *Parser) parseCommand(input string) (Command, error) {
	input = p.shell.substituteEnvVars(input)

	tokens := p.tokenize(input)

	cmd, redirections := p.parseRedirections(tokens)

	if len(tokens) > 0 && tokens[len(tokens)-1] == "&" {
		cmd.Background = true
		tokens = tokens[:len(tokens)-1]
	}

	if len(tokens) > 0 {
		cmd.Name = tokens[0]
		cmd.Args = tokens[1:]
	}

	cmd.Redirections = redirections

	return cmd, nil
}

// tokenize splits input into tokens while preserving quoted strings
func (p *Parser) tokenize(input string) []string {
	var tokens []string
	var current strings.Builder
	var inQuotes bool
	var quoteChar byte

	for i := 0; i < len(input); i++ {
		char := input[i]

		if char == '"' || char == '\'' {
			if !inQuotes {
				inQuotes = true
				quoteChar = char
			} else if char == quoteChar {
				inQuotes = false
			} else {
				current.WriteByte(char)
			}
		} else if char == ' ' && !inQuotes {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		} else {
			current.WriteByte(char)
		}
	}

	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}

// parseRedirections extracts redirection operators and filenames
func (p *Parser) parseRedirections(tokens []string) (Command, []Redirection) {
	var redirections []Redirection
	var filteredTokens []string

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]

		if p.isRedirection(token) {
			if i+1 < len(tokens) {
				redir := Redirection{
					Type:     token,
					Filename: tokens[i+1],
				}

				switch token {
				case ">", ">>":
					redir.FD = 1
				case "<":
					redir.FD = 0
				case "2>", "2>>":
					redir.FD = 2
				}

				redirections = append(redirections, redir)
				i++
			}
		} else {
			filteredTokens = append(filteredTokens, token)
		}
	}

	return Command{}, redirections
}

// isRedirection checks if a token is a redirection operator
func (p *Parser) isRedirection(token string) bool {
	redirections := []string{">", "<", ">>", "2>", "2>>"}
	for _, redir := range redirections {
		if token == redir {
			return true
		}
	}
	return false
}

// applyRedirections applies redirections to a command
func (p *Parser) applyRedirections(cmd *Command) error {
	for _, redir := range cmd.Redirections {
		switch redir.Type {
		case ">":
			file, err := os.Create(redir.Filename)
			if err != nil {
				return fmt.Errorf("failed to create file %s: %v", redir.Filename, err)
			}
			cmd.Stdout = file

		case ">>":
			file, err := os.OpenFile(redir.Filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return fmt.Errorf("failed to append to file %s: %v", redir.Filename, err)
			}
			cmd.Stdout = file

		case "<":
			file, err := os.Open(redir.Filename)
			if err != nil {
				return fmt.Errorf("failed to open file %s: %v", redir.Filename, err)
			}
			cmd.Stdin = file

		case "2>":
			file, err := os.Create(redir.Filename)
			if err != nil {
				return fmt.Errorf("failed to create stderr file %s: %v", redir.Filename, err)
			}
			cmd.Stderr = file

		case "2>>":
			file, err := os.OpenFile(redir.Filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return fmt.Errorf("failed to append to stderr file %s: %v", redir.Filename, err)
			}
			cmd.Stderr = file
		}
	}

	return nil
}
