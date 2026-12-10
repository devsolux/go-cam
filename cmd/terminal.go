package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fatih/color"
)

var globalTerm *Terminal

func init() {
	globalTerm = NewTerminal()
}

// STEPS
type outputLevel int

const (
	levelDebug outputLevel = iota
	levelInfo
	levelError
)

type stepOutput struct {
	content string
	level   outputLevel
}

type step struct {
	queue []stepOutput
}

func (s *step) pushDebug(content string) {
	s.queue = append(s.queue, stepOutput{
		level:   levelDebug,
		content: content,
	})
}

func (s *step) pushInfo(content string) {
	s.queue = append(s.queue, stepOutput{
		level:   levelInfo,
		content: content,
	})
}

func (s *step) pushError(content string) {
	s.queue = append(s.queue, stepOutput{
		level:   levelError,
		content: content,
	})
}

func (t *Terminal) StartStep(label string) {
	if t.step != nil {
		t.EndStep()
	}
	_, _ = fmt.Fprint(t.defaultOutput, label, "...")
	t.step = &step{}
}

func StartStep(label string) {
	globalTerm.StartStep(label)
}

func (t *Terminal) StartStepf(format string, a ...any) {
	t.StartStep(fmt.Sprintf(format, a...))
}

func StartStepf(format string, a ...any) {
	globalTerm.StartStepf(format, a...)
}

func (t *Terminal) FailStep(err error) error {
	if t.step == nil {
		return err
	}
	_, _ = fmt.Fprintln(t.defaultOutput, Failure("ko"))
	t.printQueue()
	t.step = nil
	return err
}

func FailStep(err error) error {
	return globalTerm.FailStep(err)
}

func (t *Terminal) FailStepf(format string, a ...any) error {
	return t.FailStep(fmt.Errorf(format, a...))
}

func FailStepf(format string, a ...any) error {
	return globalTerm.FailStepf(format, a...)
}

func (t *Terminal) EndStep() {
	if t.step == nil {
		return
	}
	_, _ = fmt.Fprintln(t.defaultOutput, Success("ok"))
	t.printQueue()
	t.step = nil
}

func EndStep() {
	globalTerm.EndStep()
}

func (t *Terminal) printQueue() {
	if t == nil || t.step == nil {
		return
	}
	for _, output := range t.step.queue {
		output.content = strings.TrimSuffix(output.content, "\n")
		output.content = strings.ReplaceAll(output.content, "\n", "\n    ")
		switch output.level {
		case levelDebug:
			if t.debug {
				_, _ = fmt.Fprintf(t.defaultOutput, "  > %s\n", Trace(output.content))
			}
		case levelInfo:
			_, _ = fmt.Fprintf(t.defaultOutput, "  > %s\n", Trace(output.content))
		case levelError:
			_, _ = fmt.Fprintf(t.errorOutput, "  > %s\n", Failure(output.content))
		}
	}
}

// STEPS

// TerminalOption is an alias for a terminal option function.
// Alias keeps backward compatibility with existing func(*Terminal) options.
type TerminalOption = func(*Terminal)

// TerminalAPI defines the minimal interface exposed by the terminal.
type TerminalAPI interface {
	StartStep(string)
	FailStepf(string, ...any) error
	Infoln(...any)
	Debugf(string, ...any)
	EndStep()
}

// It can write to and prompt users in a command-line interface.
type Terminal struct {
	// Writer on which the Info and Debug outputs are written.
	defaultOutput io.Writer
	// Writer on which the Error outputs are written.
	errorOutput io.Writer
	// Reader from which the user's response to the prompt is read.
	reader *bufio.Reader

	// Current step that is in progress. When a task is in progress, outputs
	// are queued and will be printed once the task is over.
	step *step

	// Whether or not Debug outputs are enabled. If this is disabled, Debug
	// outputs are not shown to the user.
	debug bool

	// Whether or not this terminal should be interactive. If this is set to
	// false, prompts will never prompt the user and always return default
	// values. This can be useful for running outside of a TTY.
	interactive bool
}

var (
	// Success colors a message in bold green to represent success.
	Success = color.New(color.FgGreen, color.Bold).SprintFunc()

	// Failure colors a message in bold red to represent failure.
	Failure = color.New(color.FgRed, color.Bold).SprintFunc()

	// Trace colors a message in faint white (usually rendered in gray)
	// to represent an output of low importance for the user.
	Trace = color.New(color.FgHiWhite, color.Faint).SprintFunc()

	// Important colors a message in bold to represent an important information.
	Important = color.New(color.Bold).SprintFunc()

	// Link colors a message in underlined blue to represent a clickable link.
	Link = color.New(color.FgBlue, color.Underline).SprintFunc()
)

const (
	// Check displays ✔
	SymbolCheck = "\xe2\x9c\x94"

	// Cross displays ✖
	SymbolCross = "\xe2\x9c\x96"

	// LeftArrow displays ❮
	SymbolLeftArrow = "\xe2\x9d\xae"

	// RightArrow displays ❯
	SymbolRightArrow = "\xe2\x9d\xaf"

	// LeftTriangle displays ◀
	SymbolLeftTriangle = "\xe2\x97\x80"

	// RightTriangle displays ▶
	SymbolRightTriangle = "\xe2\x96\xb6"
)

// NewTerminal creates a new Terminal.
func NewTerminal(options ...TerminalOption) *Terminal {
	term := &Terminal{
		defaultOutput: os.Stdout,
		errorOutput:   os.Stderr,
		reader:        bufio.NewReader(os.Stdin),
		interactive:   true,
	}

	for _, option := range options {
		if option != nil {
			option(term)
		}
	}

	return term
}

// WithDebugs enables or disables the terminal debugs mode.
func WithDebugs(enabled bool) TerminalOption {
	return func(term *Terminal) {
		term.debug = enabled
	}
}

// WithDefaultOutput sets the default writer on the terminal.
func WithDefaultOutput(writer io.Writer) TerminalOption {
	return func(term *Terminal) {
		if writer != nil {
			term.defaultOutput = writer
		}
	}
}

// WithErrorOutput sets the error writer on the terminal.
func WithErrorOutput(writer io.Writer) TerminalOption {
	return func(term *Terminal) {
		if writer != nil {
			term.errorOutput = writer
		}
	}
}

// WithReader sets the reader on the Terminal. By default, if this
// option is not used, the default reader will be os.Stdin.
func WithReader(reader io.Reader) TerminalOption {
	return func(term *Terminal) {
		if reader != nil {
			term.reader = bufio.NewReader(reader)
		}
	}
}

// WithColors sets the use of colors in the terminal. By default, whether or not
// colors are enabled depends on the user's TTY, but this option can be used
// to force colors to be enabled or disabled.
func WithColors(enabled bool) TerminalOption {
	return func(_ *Terminal) {
		color.NoColor = !enabled
	}
}

// WithInteractive enables or disables the terminal interactive mode.
func WithInteractive(enabled bool) TerminalOption {
	return func(term *Terminal) {
		term.interactive = enabled
	}
}

// SetTerminalOptions applies options to the global terminal.
func SetTerminalOptions(options ...TerminalOption) {
	for _, option := range options {
		if option != nil {
			option(globalTerm)
		}
	}
}

// Info writes an info output on the terminal's default writer.
func (t *Terminal) Info(a ...any) {
	if t.step != nil {
		t.step.pushInfo(fmt.Sprint(a...))
		return
	}

	_, _ = fmt.Fprint(t.defaultOutput, a...)
}

// Info writes an info output on the global terminal's default writer.
func Info(a ...any) {
	globalTerm.Info(a...)
}

// Infoln writes an info output on the terminal's default writer
// and appends a newline to its input.
func (t *Terminal) Infoln(a ...any) {
	if t.step != nil {
		t.step.pushInfo(fmt.Sprintln(a...))
		return
	}

	_, _ = fmt.Fprintln(t.defaultOutput, a...)
}

// Infoln writes an info output on the global terminal's default writer
// and appends a newline to its input.
func Infoln(a ...any) {
	globalTerm.Infoln(a...)
}

// Infof formats according to a format specifier and writes
// to the terminal's default writer.
func (t *Terminal) Infof(format string, a ...any) {
	if t.step != nil {
		t.step.pushInfo(fmt.Sprintf(format, a...))
		return
	}

	_, _ = fmt.Fprintf(t.defaultOutput, format, a...)
}

// Infof formats according to a format specifier and writes
// to the global terminal's default writer.
func Infof(format string, a ...any) {
	globalTerm.Infof(format, a...)
}

// Debug writes a debug output on the terminal's default writer if
// the debug outputs are enabled.
func (t *Terminal) Debug(a ...any) {
	if !t.debug {
		return
	}

	if t.step != nil {
		t.step.pushDebug(fmt.Sprint(a...))
		return
	}

	_, _ = fmt.Fprint(t.defaultOutput, a...)
}

// Debug writes a debug output on the global terminal's default writer if
// the debug outputs are enabled.
func Debug(a ...any) {
	globalTerm.Debug(a...)
}

// Debugln writes a debug output on the terminal's default writer if
// the debug outputs are enabled and appends a newline to its input.
func (t *Terminal) Debugln(a ...any) {
	if !t.debug {
		return
	}

	if t.step != nil {
		t.step.pushDebug(fmt.Sprintln(a...))
		return
	}

	_, _ = fmt.Fprintln(t.defaultOutput, a...)
}

// Debugln writes a debug output on the global terminal's default writer if
// the debug outputs are enabled and appends a newline to its input.
func Debugln(a ...any) {
	globalTerm.Debugln(a...)
}

// Debugf formats according to a format specifier and writes
// to the terminal's default writer if the debug outputs are enabled.
func (t *Terminal) Debugf(format string, a ...any) {
	if !t.debug {
		return
	}

	if t.step != nil {
		t.step.pushDebug(fmt.Sprintf(format, a...))
		return
	}

	_, _ = fmt.Fprintf(t.defaultOutput, format, a...)
}

// Debugf formats according to a format specifier and writes
// to the global terminal's default writer if the debug outputs are enabled.
func Debugf(format string, a ...any) {
	globalTerm.Debugf(format, a...)
}

// Error writes an error output on the terminal's error writer.
func (t *Terminal) Error(a ...any) {
	if t.step != nil {
		t.step.pushError(fmt.Sprint(a...))
		return
	}

	_, _ = fmt.Fprint(t.errorOutput, a...)
}

// Error writes an error output on the global terminal's error writer.
func Error(a ...any) {
	globalTerm.Error(a...)
}

// Errorln writes an error output on the terminal's error writer.
// It appends a newline to its input.
func (t *Terminal) Errorln(a ...any) {
	if t.step != nil {
		t.step.pushError(fmt.Sprintln(a...))
		return
	}

	_, _ = fmt.Fprintln(t.errorOutput, a...)
}

// Errorln writes an error output on the global terminal's error writer.
// It appends a newline to its input.
func Errorln(a ...any) {
	globalTerm.Errorln(a...)
}

// Errorf formats according to a format specifier and writes
// to the terminal's error writer.
func (t *Terminal) Errorf(format string, a ...any) {
	if t.step != nil {
		t.step.pushError(fmt.Sprintf(format, a...))
		return
	}

	_, _ = fmt.Fprintf(t.errorOutput, format, a...)
}

// Errorf formats according to a format specifier and writes
// to the global terminal's error writer.
func Errorf(format string, a ...any) {
	globalTerm.Errorf(format, a...)
}
