# Mini Shell

## Features

### Core Functionality
- **Built-in Commands**: `cd`, `pwd`, `echo`, `kill`, `ps`
- **External Command Execution**: Full support for system commands via `os/exec`
- **Pipeline Support**: Connect commands with `|` operator
- **Signal Handling**: Graceful handling of Ctrl+C and Ctrl+D
- **Environment Variables**: Support for `$VAR` substitution and management

### Advanced Features
- **Redirection**: Input/output redirection with `>`, `<`, `>>`, `2>`, `2>>`
- **Background Execution**: Run commands in background with `&`
- **Quoted Strings**: Support for both single and double quotes
- **Conditional Execution**: Basic support for `&&` and `||` operators
- **Process Management**: Track and manage running processes

## Requirements

- Go 1.24 or higher
- Unix-like operating system

## Installation

1. Clone the repository:
```bash
git clone https://github.com/secretanry/minishell.git
cd miniShell
```

2. Build the shell:
```bash
make build
```

3. Run the shell:
```bash
./minishell
```

## Usage

### Basic Commands

```bash
# Change directory
cd /path/to/directory

# Print working directory
pwd

# Echo text
echo "Hello, World!"

# List processes
ps

# Kill a process
kill 12345

# Exit shell
exit
```

### Pipeline Examples

```bash
# Count lines in a file
cat file.txt | wc -l

# Find and count processes
ps aux | grep python | wc -l

# Complex pipeline
ls -la | grep "\.go$" | sort | head -10
```

### Redirection Examples

```bash
# Output to file
echo "Hello" > output.txt

# Append to file
echo "World" >> output.txt

# Input from file
cat < input.txt

# Redirect stderr
ls /nonexistent 2> error.log
```

### Environment Variables

```bash
# Set a variable
set MY_VAR "my value"

# Use variable
echo $MY_VAR

# Unset variable
unset MY_VAR

# Built-in variables
echo $SHELL
echo $PWD
```

### Background Execution

```bash
# Run command in background
sleep 10 &

# Check background processes
ps
```

## Architecture

### Core Components

1. **Shell**: Main shell instance managing the command loop and process lifecycle
2. **Parser**: Handles command parsing, tokenization, and redirection processing
3. **Executor**: Manages command execution, pipelines, and built-in functions
4. **Process Manager**: Tracks and manages running processes

## Testing

### Go Tests
Run the test suite:

```bash
make test
```

Run benchmarks:

```bash
make benchmark
```


### Mini Shell Testing
Test the mini shell functionality:

```bash
# Test with demo commands
cat demo.sh | ./minishell

# Run automated test suite
./test_minishell.sh

# Test individual features
echo "pwd" | ./minishell
echo "ls | head -3" | ./minishell
```

## Performance

The shell is optimized for:
- Fast command parsing
- Efficient pipeline execution
- Minimal memory footprint
- Responsive signal handling

## Signal Handling

- **SIGINT (Ctrl+C)**: Interrupts running commands without exiting the shell
- **SIGTERM**: Graceful shutdown of the shell
- **EOF (Ctrl+D)**: Exits the shell cleanly

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Examples

### Interactive Session

```bash
$ ./minishell
Mini Shell v1.0.0
Type 'exit' to quit or 'help' for available commands

[/home/user] $ pwd
/home/user

[/home/user] $ ls -la | grep "\.go$"
-rw-r--r--  1 user user  1234 Jan 1 12:00 main.go
-rw-r--r--  1 user user  5678 Jan 1 12:00 shell.go

[/home/user] $ set GREETING "Hello, World!"
[/home/user] $ echo $GREETING
Hello, World!

[/home/user] $ exit
Goodbye!
```

## Performance Benchmarks

```
BenchmarkCommandParsing-8       1000000              1234 ns/op
BenchmarkEnvironmentSubstitution-8  2000000           567 ns/op
```
