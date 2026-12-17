package logger

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/liamg/tml"
	"golang.org/x/term"
)

// Logger renders traitor's output through a shared set of styled helpers, so
// every exploit's output looks the same. Copy it freely; it holds no state.
type Logger struct {
	title    string
	silenced bool
}

func init() {
	if os.Getenv("NO_COLOR") != "" || !term.IsTerminal(int(os.Stdout.Fd())) {
		tml.DisableFormatting()
	}
}

func New() Logger {
	return Logger{}
}

func (logger Logger) Silenced() Logger {
	logger.silenced = true
	return logger
}

func (logger Logger) WithTitle(title string) Logger {
	logger.title = title
	return logger
}

// emit writes one line, preceded by a carriage return so it overwrites any
// in-place prompt (e.g. a sudo password line) left on the current column. tmpl
// is a TML template holding exactly one %s, filled with the formatted message.
func (logger Logger) emit(tmpl, format string, args ...interface{}) {
	if logger.silenced {
		return
	}
	_ = tml.Printf("\r"+tmpl+"\r\n", fmt.Sprintf(format, args...))
}

// Printf keeps the original entry point working: a titled logger renders an
// indented sub-step, an untitled one a top-level step.
func (logger Logger) Printf(format string, args ...interface{}) {
	if logger.title == "" {
		logger.Step(format, args...)
		return
	}
	logger.Detail(format, args...)
}

// Banner prints the traitor logo in grey, with the version beside it.
func (logger Logger) Banner(version string) {
	if logger.silenced {
		return
	}
	_ = tml.Printf("\r\n<darkgrey>▀█▀ █▀█ ▄▀█ █ ▀█▀ █▀█ █▀█</darkgrey>\r\n")
	_ = tml.Printf("<darkgrey>░█░ █▀▄ █▀█ █ ░█░ █▄█ █▀▄</darkgrey> <dim>%s</dim>\r\n\r\n", version)
}

// Context prints a single dim line of machine facts under the banner.
func (logger Logger) Context(parts ...string) {
	if logger.silenced || len(parts) == 0 {
		return
	}
	logger.emit("<dim>%s</dim>", "%s", strings.Join(parts, "  ·  "))
}

func (logger Logger) Step(format string, args ...interface{}) {
	logger.emit("<dim>›</dim> <dim>%s</dim>", format, args...)
}

// categoryIcons maps an exploit's category (the part of its name before the
// colon) to a bullet that hints at what it is.
var categoryIcons = map[string]string{
	"docker":       "🐳",
	"kernel":       "🐧",
	"sudo":         "🥪",
	"polkit":       "🪪",
	"capabilities": "🧢",
	"group":        "👥",
	"gtfobins":     "🐚",
	"suid":         "🪄",
	"writable":     "📝",
	"enum":         "🔎",
}

// Icon returns the bullet for an exploit name's category, or a plain dot.
func Icon(title string) string {
	if cat, _, ok := strings.Cut(title, ":"); ok {
		if i, known := categoryIcons[cat]; known {
			return i
		}
	}
	return "●"
}

// Finding announces a detected weakness, named by the logger's title and
// prefixed with a bullet hinting at its category.
func (logger Logger) Finding(format string, args ...interface{}) {
	if logger.silenced {
		return
	}
	_ = tml.Printf("\r%s <bold>%s</bold>  <dim>%s</dim>\r\n", Icon(logger.title), logger.title, fmt.Sprintf(format, args...))
}

func (logger Logger) Detail(format string, args ...interface{}) {
	logger.emit("  <dim>·</dim> <dim>%s</dim>", format, args...)
}

// Confirm asks, inline, whether to exploit the named finding now. The cursor
// is left after the prompt for the answer.
func (logger Logger) Confirm(name string) {
	if logger.silenced {
		return
	}
	_ = tml.Printf("\r\n<lightgreen>?</lightgreen> Exploit %s <bold>%s</bold> now? <dim>[y/N]</dim> ", Icon(name), name)
}

// MenuHeader opens a numbered list of the ways to root.
func (logger Logger) MenuHeader(n int) {
	if logger.silenced {
		return
	}
	_ = tml.Printf("\r\n<bold>%d ways to root</bold>\r\n", n)
}

// Option prints one numbered exploit choice.
func (logger Logger) Option(num int, name string) {
	if logger.silenced {
		return
	}
	_ = tml.Printf("  <bold>%d</bold>  %s <bold>%s</bold>\r\n", num, Icon(name), name)
}

// OptionPlain prints a numbered non-exploit choice, such as "none".
func (logger Logger) OptionPlain(num int, text string) {
	if logger.silenced {
		return
	}
	_ = tml.Printf("  <dim>%d  %s</dim>\r\n", num, text)
}

// Prompt asks an inline question, leaving the cursor after it for the answer.
func (logger Logger) Prompt(format string, args ...interface{}) {
	if logger.silenced {
		return
	}
	_ = tml.Printf("<lightgreen>?</lightgreen> %s ", fmt.Sprintf(format, args...))
}

func (logger Logger) Success(format string, args ...interface{}) {
	logger.emit("  <lightgreen>✓</lightgreen> %s", format, args...)
}

func (logger Logger) Warn(format string, args ...interface{}) {
	logger.emit("  <yellow>!</yellow> %s", format, args...)
}

func (logger Logger) Error(format string, args ...interface{}) {
	logger.emit("<lightred>✗</lightred> <dim>%s</dim>", format, args...)
}

// Shell prints a full-width rule marking where an interactive root shell
// begins; the operator exits it to let the exploit clean up.
func (logger Logger) Shell() {
	if logger.silenced {
		return
	}
	const label = "── root shell · exit to clean up "
	n := termWidth() - len([]rune(label))
	if n < 4 {
		n = 4
	}
	_ = tml.Printf("\r\n<darkgrey>──</darkgrey> <lightgreen>root shell</lightgreen> <dim>· exit to clean up</dim> <darkgrey>%s</darkgrey>\r\n", strings.Repeat("─", n))
}

// Heading prints a blank line followed by a bold section heading.
func (logger Logger) Heading(text string) {
	if logger.silenced {
		return
	}
	_ = tml.Printf("\r\n<bold>%s</bold>\r\n", text)
}

// Advice prints hardening guidance for one finding under --harden: the finding
// name on its own line, with each line of advice indented beneath it.
func (logger Logger) Advice(name, text string) {
	if logger.silenced {
		return
	}
	_ = tml.Printf("\r<yellow>⚑</yellow> <bold>%s</bold>\r\n", name)
	for _, line := range strings.Split(text, "\n") {
		_ = tml.Printf("  <dim>%s</dim>\r\n", line)
	}
}

// Footer closes a scan: how many ways to root were found, how many methods ran,
// how long it took, and one command to exploit a finding.
func (logger Logger) Footer(ways, checked int, elapsed time.Duration, suggest string) {
	if logger.silenced {
		return
	}
	noun := "ways"
	if ways == 1 {
		noun = "way"
	}
	_ = tml.Printf("\r\n<bold>%d %s to root</bold>  <darkgrey>·</darkgrey>  <dim>%d checked · %s</dim>\r\n", ways, noun, checked, elapsed.Round(time.Millisecond))
	if suggest != "" {
		_ = tml.Printf("<dim>exploit one with</dim>  traitor --exploit %s\r\n", suggest)
	}
}

func termWidth() int {
	if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 {
		return w
	}
	return 72
}
