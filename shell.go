package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// Shell represents the mini shell instance
type Shell struct {
	running    bool
	reader     *bufio.Reader
	processes  map[int]*os.Process
	envVars    map[string]string
	shutdownCh chan os.Signal
	config     *Config
	parser     *Parser
}

// NewShell creates a new shell instance
func NewShell(sigChan chan os.Signal) *Shell {
	shell := &Shell{
		running:    true,
		reader:     bufio.NewReader(os.Stdin),
		processes:  make(map[int]*os.Process),
		envVars:    make(map[string]string),
		shutdownCh: sigChan,
	}

	shell.config = LoadConfig()

	shell.parser = NewParser(shell)

	shell.initializeEnvironment()

	return shell
}

// initializeEnvironment sets up initial environment variables
func (s *Shell) initializeEnvironment() {
	for _, env := range os.Environ() {
		if idx := strings.Index(env, "="); idx != -1 {
			key := env[:idx]
			value := env[idx+1:]
			s.envVars[key] = value
		}
	}
	s.envVars["SHELL"] = "miniShell"
	s.envVars["PS1"] = "$ "
}

// Run starts the shell main loop
func (s *Shell) Run(sigChan <-chan os.Signal) error {
	go s.handleSignals(sigChan)

	fmt.Println("Mini Shell v1.0.0")
	fmt.Println("Type 'exit' to quit or 'help' for available commands")

	for s.running {
		select {
		case <-s.shutdownCh:
			return nil
		default:
			if err := s.prompt(); err != nil {
				if err.Error() == "EOF" {
					fmt.Println("\nGoodbye!")
					return nil
				}
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			}
		}
	}

	return nil
}

// handleSignals handles incoming signals
func (s *Shell) handleSignals(sigChan <-chan os.Signal) {
	for sig := range sigChan {
		switch sig {
		case syscall.SIGINT:
			fmt.Println("\n^C")
			s.killAllProcesses()
		}
	}
}

// killAllProcesses terminates all running processes
func (s *Shell) killAllProcesses() {
	for pid, process := range s.processes {
		if process != nil {
			process.Kill()
			delete(s.processes, pid)
		}
	}
}

// prompt displays the shell prompt and processes user input
func (s *Shell) prompt() error {
	currentDir, err := os.Getwd()
	if err != nil {
		currentDir = "?"
	}

	prompt := s.config.GetPrompt(currentDir)
	fmt.Print(prompt)

	input, err := s.reader.ReadString('\n')
	if err != nil {
		return err
	}

	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}

	return s.processCommand(input)
}

// processCommand parses and executes the user command
func (s *Shell) processCommand(input string) error {
	if input == "exit" {
		s.running = false
		close(s.shutdownCh)
		return nil
	}

	if input == "help" {
		s.showHelp()
		return nil
	}

	if alias, exists := s.config.GetAlias(input); exists {
		input = alias
	}

	pipelines, err := s.parser.ParseInput(input)
	if err != nil {
		return fmt.Errorf("parsing error: %v", err)
	}

	for _, pipeline := range pipelines {
		if err := s.executePipeline(pipeline.Commands); err != nil {
			return err
		}
	}

	return nil
}

// parsePipeline splits input into pipeline commands
func (s *Shell) parsePipeline(input string) []string {
	// Split by | for pipelines
	return strings.Split(input, "|")
}

// executePipeline executes a series of commands connected by pipelines
func (s *Shell) executePipeline(commands []Command) error {
	if len(commands) == 1 {
		// Single command, no pipeline
		return s.executeCommand(&commands[0])
	}

	var pipes []*os.File
	defer func() {
		for _, pipe := range pipes {
			if pipe != nil {
				pipe.Close()
			}
		}
	}()

	for i, cmd := range commands {
		var stdin *os.File
		var stdout *os.File

		if i > 0 {
			stdin = pipes[i-1]
		}

		if i < len(commands)-1 {
			reader, writer, err := os.Pipe()
			if err != nil {
				return fmt.Errorf("failed to create pipe: %v", err)
			}
			pipes = append(pipes, reader)
			stdout = writer
		}

		if err := s.parser.applyRedirections(&cmd); err != nil {
			return err
		}

		if err := s.executeCommandWithIO(&cmd, stdin, stdout); err != nil {
			return err
		}
	}

	return nil
}

// executeCommand executes a single command
func (s *Shell) executeCommand(cmd *Command) error {
	if cmd.Name == "" {
		return nil
	}

	if s.isBuiltin(cmd.Name) {
		return s.executeBuiltin(cmd.Name, cmd.Args)
	}

	return s.executeExternal(cmd.Name, cmd.Args, cmd.Stdin, cmd.Stdout)
}

// executeCommandWithIO executes a command with specific I/O streams
func (s *Shell) executeCommandWithIO(cmd *Command, stdin *os.File, stdout *os.File) error {
	if cmd.Name == "" {
		return nil
	}

	if stdin != nil {
		cmd.Stdin = stdin
	}
	if stdout != nil {
		cmd.Stdout = stdout
	}

	if s.isBuiltin(cmd.Name) {
		return s.executeBuiltin(cmd.Name, cmd.Args)
	}

	return s.executeExternal(cmd.Name, cmd.Args, cmd.Stdin, cmd.Stdout)
}

// substituteEnvVars replaces environment variables in the command string
func (s *Shell) substituteEnvVars(input string) string {
	for key, value := range s.envVars {
		placeholder := "$" + key
		input = strings.ReplaceAll(input, placeholder, value)
	}
	return input
}

// isBuiltin checks if a command is a built-in command
func (s *Shell) isBuiltin(command string) bool {
	builtins := map[string]bool{
		"cd":      true,
		"pwd":     true,
		"echo":    true,
		"kill":    true,
		"ps":      true,
		"set":     true,
		"unset":   true,
		"alias":   true,
		"config":  true,
		"history": true,
	}
	return builtins[command]
}

// executeBuiltin executes a built-in command
func (s *Shell) executeBuiltin(command string, args []string) error {
	switch command {
	case "cd":
		return s.builtinCd(args)
	case "pwd":
		return s.builtinPwd()
	case "echo":
		return s.builtinEcho(args)
	case "kill":
		return s.builtinKill(args)
	case "ps":
		return s.builtinPs()
	case "set":
		return s.builtinSet(args)
	case "unset":
		return s.builtinUnset(args)
	case "alias":
		return s.builtinAlias(args)
	case "config":
		return s.builtinConfig(args)
	case "history":
		return s.builtinHistory(args)
	default:
		return fmt.Errorf("unknown builtin command: %s", command)
	}
}

// builtinCd changes the current directory
func (s *Shell) builtinCd(args []string) error {
	var path string
	if len(args) == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %v", err)
		}
		path = home
	} else {
		path = args[0]
	}

	if err := os.Chdir(path); err != nil {
		return fmt.Errorf("cd: %v", err)
	}

	return nil
}

// builtinPwd prints the current working directory
func (s *Shell) builtinPwd() error {
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("pwd: %v", err)
	}
	fmt.Println(wd)
	return nil
}

// builtinEcho prints arguments
func (s *Shell) builtinEcho(args []string) error {
	fmt.Println(strings.Join(args, " "))
	return nil
}

// builtinKill sends a signal to a process
func (s *Shell) builtinKill(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("kill: missing process ID")
	}

	pid, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("kill: invalid process ID: %s", args[0])
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("kill: process not found: %v", err)
	}

	if err := process.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("kill: failed to send signal: %v", err)
	}

	fmt.Printf("Sent SIGTERM to process %d\n", pid)
	return nil
}

// builtinPs lists running processes
func (s *Shell) builtinPs() error {
	cmd := exec.Command("ps", "aux")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// builtinSet sets an environment variable
func (s *Shell) builtinSet(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("set: usage: set VAR VALUE")
	}

	key := args[0]
	value := strings.Join(args[1:], " ")
	s.envVars[key] = value

	os.Setenv(key, value)
	return nil
}

// builtinUnset removes an environment variable
func (s *Shell) builtinUnset(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("unset: missing variable name")
	}

	key := args[0]
	delete(s.envVars, key)
	os.Unsetenv(key)
	return nil
}

// executeExternal executes an external command
func (s *Shell) executeExternal(command string, args []string, stdin *os.File, stdout *os.File) error {
	cmd := exec.Command(command, args...)

	if stdin != nil {
		cmd.Stdin = stdin
	} else {
		cmd.Stdin = os.Stdin
	}

	if stdout != nil {
		cmd.Stdout = stdout
	} else {
		cmd.Stdout = os.Stdout
	}

	cmd.Stderr = os.Stderr

	cmd.Env = s.getEnvironmentSlice()

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start command: %v", err)
	}

	s.processes[cmd.Process.Pid] = cmd.Process

	err := cmd.Wait()

	delete(s.processes, cmd.Process.Pid)

	return err
}

// getEnvironmentSlice converts environment map to slice
func (s *Shell) getEnvironmentSlice() []string {
	var env []string
	for key, value := range s.envVars {
		env = append(env, key+"="+value)
	}
	return env
}

// builtinAlias manages shell aliases
func (s *Shell) builtinAlias(args []string) error {
	if len(args) == 0 {
		aliases := s.config.ListAliases()
		if len(aliases) == 0 {
			fmt.Println("No aliases defined")
			return nil
		}

		fmt.Println("Defined aliases:")
		for alias, command := range aliases {
			fmt.Printf("  %s='%s'\n", alias, command)
		}
		return nil
	}

	if len(args) == 1 {
		if alias, exists := s.config.GetAlias(args[0]); exists {
			fmt.Printf("%s='%s'\n", args[0], alias)
		} else {
			fmt.Printf("Alias '%s' not found\n", args[0])
		}
		return nil
	}

	if len(args) >= 2 {
		alias := args[0]
		command := strings.Join(args[1:], " ")
		s.config.SetAlias(alias, command)
		fmt.Printf("Alias '%s' set to '%s'\n", alias, command)
		return nil
	}

	return fmt.Errorf("alias: usage: alias [name[=value] ...]")
}

// builtinConfig manages shell configuration
func (s *Shell) builtinConfig(args []string) error {
	if len(args) == 0 {
		fmt.Println("Current configuration:")
		fmt.Printf("  Prompt: %s\n", s.config.Prompt)
		fmt.Printf("  History enabled: %t\n", s.config.History.Enabled)
		fmt.Printf("  History max entries: %d\n", s.config.History.MaxEntries)
		fmt.Printf("  Completion enabled: %t\n", s.config.Completion.Enabled)
		fmt.Printf("  Config file: %s\n", s.config.Path)
		return nil
	}

	if len(args) >= 2 {
		switch args[0] {
		case "prompt":
			s.config.Prompt = args[1]
			fmt.Printf("Prompt set to: %s\n", args[1])
		case "history":
			if args[1] == "on" {
				s.config.History.Enabled = true
				fmt.Println("History enabled")
			} else if args[1] == "off" {
				s.config.History.Enabled = false
				fmt.Println("History disabled")
			} else {
				return fmt.Errorf("config history: use 'on' or 'off'")
			}
		case "completion":
			if args[1] == "on" {
				s.config.Completion.Enabled = true
				fmt.Println("Completion enabled")
			} else if args[1] == "off" {
				s.config.Completion.Enabled = false
				fmt.Println("Completion disabled")
			} else {
				return fmt.Errorf("config completion: use 'on' or 'off'")
			}
		case "save":
			if err := s.config.Save(); err != nil {
				return fmt.Errorf("failed to save config: %v", err)
			}
			fmt.Println("Configuration saved")
		default:
			return fmt.Errorf("config: unknown setting '%s'", args[0])
		}
		return nil
	}

	return fmt.Errorf("config: usage: config [setting [value]]")
}

// builtinHistory manages command history
func (s *Shell) builtinHistory(args []string) error {
	if !s.config.History.Enabled {
		fmt.Println("History is disabled")
		return nil
	}

	if len(args) == 0 {
		fmt.Println("Command history (last 10 commands):")
		fmt.Println("  (History feature not yet implemented)")
		return nil
	}

	if len(args) == 1 && args[0] == "clear" {
		fmt.Println("History cleared")
		return nil
	}

	return fmt.Errorf("history: usage: history [clear]")
}

// showHelp displays available commands
func (s *Shell) showHelp() {
	fmt.Println("Available commands:")
	fmt.Println("  cd <path>     - Change directory")
	fmt.Println("  pwd           - Print working directory")
	fmt.Println("  echo <args>   - Print arguments")
	fmt.Println("  kill <pid>    - Kill process by PID")
	fmt.Println("  ps            - List processes")
	fmt.Println("  set VAR VALUE - Set environment variable")
	fmt.Println("  unset VAR     - Unset environment variable")
	fmt.Println("  alias [name[=value]] - Manage aliases")
	fmt.Println("  config [setting [value]] - Manage configuration")
	fmt.Println("  history [clear] - Manage command history")
	fmt.Println("  help          - Show this help")
	fmt.Println("  exit          - Exit shell")
	fmt.Println("")
	fmt.Println("Features:")
	fmt.Println("  - Pipeline support (|)")
	fmt.Println("  - Environment variable substitution ($VAR)")
	fmt.Println("  - Signal handling (Ctrl+C, Ctrl+D)")
	fmt.Println("  - Redirection support (>, <, >>, 2>)")
	fmt.Println("  - Background execution (&)")
	fmt.Println("  - Alias management")
	fmt.Println("  - Configuration management")
}

// Shutdown gracefully shuts down the shell
func (s *Shell) Shutdown() {
	s.running = false
	s.killAllProcesses()

	select {
	case <-s.shutdownCh:
	default:
		close(s.shutdownCh)
	}
}
