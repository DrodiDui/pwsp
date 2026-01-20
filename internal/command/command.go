package command

import (
	"bufio"
	"errors"
	"strings"
)

type Command interface {
	Name() string
	Description() string
	Execute(args []string, context *CommandContext) error
	Help() string
}

type CommandContext struct {
	RootDir string
	Reader  *bufio.Reader
	Writer  *bufio.Writer
}

type CommandManager struct {
	commands map[string]Command
}

func NewCommandManager() *CommandManager {
	return &CommandManager{
		commands: make(map[string]Command),
	}
}

func (cm *CommandManager) Register(cmd Command) {
	cm.commands[cmd.Name()] = cmd
}

func (cm *CommandManager) Execute(input string, context *CommandContext) error {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return errors.New("empty command")
	}

	cmdName := parts[0]
	args := parts[1:]

	cmd, exists := cm.commands[cmdName]
	if !exists {
		return errors.New("command not found")
	}

	return cmd.Execute(args, context)
}

func (cm *CommandManager) GetCommand(name string) (Command, bool) {
	cmd, exists := cm.commands[name]
	return cmd, exists
}

func (cm *CommandManager) GetAllCommands() []Command {
	var commands []Command
	for _, cmd := range cm.commands {
		commands = append(commands, cmd)
	}
	return commands
}
