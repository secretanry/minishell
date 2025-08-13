package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestNewShell(t *testing.T) {
	shell := NewShell(make(chan os.Signal))
	if shell == nil {
		t.Fatal("NewShell() returned nil")
	}

	if !shell.running {
		t.Error("Shell should be running after creation")
	}

	if shell.processes == nil {
		t.Error("Process map should be initialized")
	}

	if shell.envVars == nil {
		t.Error("Environment variables map should be initialized")
	}
}

func TestBuiltinCommands(t *testing.T) {
	shell := NewShell(make(chan os.Signal))
	defer shell.Shutdown()

	t.Run("pwd", func(t *testing.T) {
		err := shell.builtinPwd()
		if err != nil {
			t.Errorf("pwd failed: %v", err)
		}
	})

	t.Run("echo", func(t *testing.T) {
		err := shell.builtinEcho([]string{"hello", "world"})
		if err != nil {
			t.Errorf("echo failed: %v", err)
		}
	})

	t.Run("cd", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Failed to get current directory: %v", err)
		}

		testDir := "test_dir"
		os.MkdirAll(testDir, 0755)
		defer os.RemoveAll(testDir)

		err = shell.builtinCd([]string{testDir})
		if err != nil {
			t.Errorf("cd failed: %v", err)
		}

		newDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Failed to get new directory: %v", err)
		}

		if !strings.HasSuffix(newDir, testDir) {
			t.Errorf("Expected directory to end with %s, got %s", testDir, newDir)
		}

		shell.builtinCd([]string{currentDir})
	})

	t.Run("set_unset", func(t *testing.T) {
		err := shell.builtinSet([]string{"TEST_VAR", "test_value"})
		if err != nil {
			t.Errorf("set failed: %v", err)
		}

		if shell.envVars["TEST_VAR"] != "test_value" {
			t.Error("Variable was not set correctly")
		}

		err = shell.builtinUnset([]string{"TEST_VAR"})
		if err != nil {
			t.Errorf("unset failed: %v", err)
		}

		if _, exists := shell.envVars["TEST_VAR"]; exists {
			t.Error("Variable was not unset correctly")
		}
	})
}

func TestEnvironmentVariableSubstitution(t *testing.T) {
	shell := NewShell(make(chan os.Signal))
	defer shell.Shutdown()

	shell.envVars["TEST_VAR"] = "test_value"

	result := shell.substituteEnvVars("echo $TEST_VAR")
	expected := "echo test_value"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}

	result = shell.substituteEnvVars("echo $TEST_VAR and $SHELL")
	expected = "echo test_value and miniShell"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestPipelineParsing(t *testing.T) {
	shell := NewShell(make(chan os.Signal))
	defer shell.Shutdown()

	parser := NewParser(shell)

	input := "ls | grep test | wc -l"
	pipelines, err := parser.ParseInput(input)
	if err != nil {
		t.Fatalf("Failed to parse pipeline: %v", err)
	}

	if len(pipelines) != 1 {
		t.Fatalf("Expected 1 pipeline, got %d", len(pipelines))
	}

	pipeline := pipelines[0]
	if len(pipeline.Commands) != 3 {
		t.Fatalf("Expected 3 commands, got %d", len(pipeline.Commands))
	}

	if pipeline.Commands[0].Name != "ls" {
		t.Errorf("Expected first command 'ls', got '%s'", pipeline.Commands[0].Name)
	}

	if pipeline.Commands[1].Name != "grep" {
		t.Errorf("Expected second command 'grep', got '%s'", pipeline.Commands[1].Name)
	}
	if len(pipeline.Commands[1].Args) != 1 || pipeline.Commands[1].Args[0] != "test" {
		t.Errorf("Expected grep args ['test'], got %v", pipeline.Commands[1].Args)
	}

	if pipeline.Commands[2].Name != "wc" {
		t.Errorf("Expected third command 'wc', got '%s'", pipeline.Commands[2].Name)
	}
	if len(pipeline.Commands[2].Args) != 1 || pipeline.Commands[2].Args[0] != "-l" {
		t.Errorf("Expected wc args ['-l'], got %v", pipeline.Commands[2].Args)
	}
}

func TestRedirectionParsing(t *testing.T) {
	parser := NewParser(&Shell{})

	input := "echo hello > output.txt"
	tokens := parser.tokenize(input)
	_, redirections := parser.parseRedirections(tokens)

	if len(redirections) != 1 {
		t.Fatalf("Expected 1 redirection, got %d", len(redirections))
	}

	redir := redirections[0]
	if redir.Type != ">" {
		t.Errorf("Expected redirection type '>', got '%s'", redir.Type)
	}

	if redir.Filename != "output.txt" {
		t.Errorf("Expected filename 'output.txt', got '%s'", redir.Filename)
	}

	if redir.FD != 1 {
		t.Errorf("Expected file descriptor 1, got %d", redir.FD)
	}
}

func TestExternalCommandExecution(t *testing.T) {
	shell := NewShell(make(chan os.Signal))
	defer shell.Shutdown()

	err := shell.executeExternal("echo", []string{"hello"}, nil, nil)
	if err != nil {
		t.Errorf("External command execution failed: %v", err)
	}
}

func TestSignalHandling(t *testing.T) {
	shell := NewShell(make(chan os.Signal))
	defer shell.Shutdown()

	shell.running = true

	go func() {
		time.Sleep(100 * time.Millisecond)
		shell.Shutdown()
	}()

	time.Sleep(150 * time.Millisecond)

	if shell.running {
		t.Error("Shell should be stopped after shutdown")
	}
}

func TestProcessManagement(t *testing.T) {
	shell := NewShell(make(chan os.Signal))
	defer shell.Shutdown()

	if len(shell.processes) != 0 {
		t.Error("Process map should be empty initially")
	}

	shell.killAllProcesses()
	if len(shell.processes) != 0 {
		t.Error("Process map should be empty after killing all processes")
	}
}

func TestQuotedStrings(t *testing.T) {
	parser := NewParser(&Shell{})

	input := `echo "hello world" 'test string'`
	tokens := parser.tokenize(input)

	expected := []string{"echo", "hello world", "test string"}
	if len(tokens) != len(expected) {
		t.Fatalf("Expected %d tokens, got %d", len(expected), len(tokens))
	}

	for i, token := range tokens {
		if token != expected[i] {
			t.Errorf("Token %d: expected '%s', got '%s'", i, expected[i], token)
		}
	}
}

func TestBackgroundExecution(t *testing.T) {
	parser := NewParser(&Shell{})

	input := "sleep 10 &"
	cmd, err := parser.parseCommand(input)
	if err != nil {
		t.Fatalf("Failed to parse background command: %v", err)
	}

	if !cmd.Background {
		t.Error("Command should be marked as background")
	}

	if cmd.Name != "sleep" {
		t.Errorf("Expected command 'sleep', got '%s'", cmd.Name)
	}

	if len(cmd.Args) != 1 || cmd.Args[0] != "10" {
		t.Errorf("Expected args ['10'], got %v", cmd.Args)
	}
}

// Benchmark tests for performance
func BenchmarkCommandParsing(b *testing.B) {
	parser := NewParser(&Shell{})
	input := "ls -la | grep test | wc -l > output.txt"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parser.ParseInput(input)
	}
}

func BenchmarkEnvironmentSubstitution(b *testing.B) {
	shell := NewShell(make(chan os.Signal))
	defer shell.Shutdown()
	shell.envVars["TEST_VAR"] = "test_value"
	input := "echo $TEST_VAR and $SHELL with $PATH"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		shell.substituteEnvVars(input)
	}
}
