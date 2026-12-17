package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"
	"time"

	"github.com/liamg/traitor/internal/version"

	"github.com/liamg/traitor/pkg/logger"
	"github.com/liamg/traitor/pkg/state"

	"github.com/liamg/traitor/pkg/exploits"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var runAnyExploit bool
var exploitName string
var promptForPassword bool
var skipExploits []string
var quiet bool
var hardenAdvice bool
var jsonOutput bool
var checkOnly bool

func init() {
	rootCmd.PersistentFlags().BoolVarP(&runAnyExploit, "any", "a", runAnyExploit, "Attempt to exploit a vulnerability as soon as it is detected. Provides a shell where possible.")
	rootCmd.PersistentFlags().BoolVarP(&promptForPassword, "with-password", "p", promptForPassword, "Prompt for the user password, if you know it. Can provide more GTFOBins possibilities via sudo.")
	rootCmd.PersistentFlags().StringVarP(&exploitName, "exploit", "e", exploitName, "Run the specified exploit, if the system is found to be vulnerable. Provides a shell where possible.")
	rootCmd.PersistentFlags().StringSliceVarP(&skipExploits, "skip", "k", skipExploits, "Exploit(s) to skip - specify multiple times to skip multiple exploits.")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", quiet, "Hide the banner and machine summary.")
	rootCmd.PersistentFlags().BoolVarP(&hardenAdvice, "harden", "H", hardenAdvice, "Print hardening advice for each discovered vulnerability instead of exploiting it.")
	rootCmd.PersistentFlags().BoolVarP(&checkOnly, "check", "c", checkOnly, "Only check for vulnerabilities; never attempt exploitation or prompt.")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", jsonOutput, "Output findings as JSON. Implies --check (no exploitation).")
}

var rootCmd = &cobra.Command{
	Use:   "traitor",
	Short: "Traitor is a privilege escalation framework for Linux",
	Long: `An extensible privilege escalation framework for Linux
                Complete documentation is available at https://github.com/liamg/traitor`,
	Args: cobra.ExactArgs(0),
	Run: func(cmd *cobra.Command, args []string) {

		ctx := context.Background()
		baseLog := logger.New()
		if jsonOutput {
			baseLog = baseLog.Silenced()
		}

		if !quiet {
			baseLog.Banner(version.Version)
		}

		if user, err := user.Current(); err == nil && user.Uid == "0" {
			if jsonOutput {
				emitJSON(jsonReport{Findings: []jsonFinding{}})
			} else {
				baseLog.Step("You are already root.")
			}
			return
		}

		baseLog.Step("Assessing machine state")
		localState := state.New()
		localState.HasPassword = promptForPassword
		localState.Assess()

		if !quiet {
			baseLog.Context(machineFacts(localState)...)
		}

		allExploits := exploits.Get(exploits.SpeedAny)
		baseLog.Step("Checking %d methods", len(allExploits))

		start := time.Now()
		var checked int
		var vulnNames []string
		var vulnRegs []exploits.Registration
		var infoNames []string
		var exploitable []exploits.Registration
		for _, exploit := range allExploits {
			if shouldSkip(exploit.Name) {
				continue
			}
			if exploitName != "" && exploitName != exploit.Name {
				continue
			}
			checked++

			vulnerable, done := tryExploit(ctx, exploit, localState, baseLog)
			if vulnerable {
				if info, ok := exploit.Vulnerability.(exploits.Informational); ok && info.Informational() {
					infoNames = append(infoNames, exploit.Name)
				} else {
					vulnNames = append(vulnNames, exploit.Name)
					vulnRegs = append(vulnRegs, exploit)
					if _, ok := exploit.Vulnerability.(exploits.ShellDropper); ok {
						exploitable = append(exploitable, exploit)
					}
				}
			}
			if done {
				return
			}
		}

		if jsonOutput {
			emitJSON(buildReport(localState, checked, vulnRegs))
			if len(vulnNames) > 0 {
				os.Exit(2)
			}
			return
		}
		if hardenAdvice {
			printAdvice(vulnRegs, baseLog)
			baseLog.Footer(len(vulnNames), checked, time.Since(start), "")
			return
		}
		if checkOnly {
			if len(vulnNames) == 0 {
				baseLog.Step("Nothing found to exploit.")
				return
			}
			suggest := ""
			if len(exploitable) > 0 {
				suggest = exploitable[0].Name
			}
			baseLog.Footer(len(vulnNames), checked, time.Since(start), suggest)
			os.Exit(2)
		}

		switch {
		case exploitName != "" && checked == 0:
			baseLog.Step("No exploit found for '%s'.", exploitName)
		case len(vulnNames) == 0:
			if len(infoNames) > 0 {
				baseLog.Step("No direct route to root, but %d informational finding(s) above.", len(infoNames))
			} else {
				baseLog.Step("Nothing found to exploit.")
			}
		case exploitName == "" && !runAnyExploit:
			if len(exploitable) > 0 && interactive() {
				offerExploit(ctx, exploitable, localState, baseLog)
				return
			}
			suggest := ""
			if len(exploitable) > 0 {
				suggest = exploitable[0].Name
			}
			baseLog.Footer(len(vulnNames), checked, time.Since(start), suggest)
			if len(infoNames) > 0 {
				baseLog.Step("Plus %d informational finding(s) above.", len(infoNames))
			}
		}
	},
}

// interactive reports whether we can prompt the user: both ends are a terminal.
func interactive() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

// offerExploit asks which finding to exploit and runs the chosen one, so the
// user can go from scan to root shell without re-running with --exploit.
func offerExploit(ctx context.Context, regs []exploits.Registration, s *state.State, baseLog logger.Logger) {
	var chosen *exploits.Registration
	if len(regs) == 1 {
		baseLog.Confirm(regs[0].Name)
		if yesNo(readLine()) {
			chosen = &regs[0]
		}
	} else {
		baseLog.MenuHeader(len(regs))
		for i, r := range regs {
			baseLog.Option(i+1, r.Name)
		}
		baseLog.OptionPlain(0, "none, exit")
		baseLog.Prompt("Exploit which? [0]")
		if i := parseChoice(readLine(), len(regs)); i >= 0 {
			chosen = &regs[i]
		}
	}
	if chosen == nil {
		return
	}
	runChosen(ctx, *chosen, s, baseLog)
}

// runChosen exploits one registration, recovering from a panic so a broken
// exploit reports cleanly instead of crashing the process.
func runChosen(ctx context.Context, reg exploits.Registration, s *state.State, baseLog logger.Logger) {
	log := baseLog.WithTitle(reg.Name)
	defer func() {
		if r := recover(); r != nil {
			log.Error("Recovered from panic: %v", r)
		}
	}()
	exploitShell(ctx, reg, s, log)
}

func readLine() string {
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(line)
}

func yesNo(in string) bool {
	switch strings.ToLower(in) {
	case "y", "yes":
		return true
	}
	return false
}

// parseChoice maps a menu answer to a zero-based index, or -1 for none/invalid.
func parseChoice(in string, n int) int {
	i, err := strconv.Atoi(in)
	if err != nil || i < 1 || i > n {
		return -1
	}
	return i - 1
}

// machineFacts is the one-line machine summary shown under the banner.
func machineFacts(s *state.State) []string {
	facts := []string{"traitor " + version.Version}
	if u, err := user.Current(); err == nil {
		facts = append(facts, fmt.Sprintf("%s (uid %s)", u.Username, u.Uid))
	}
	if s.Hostname != "" {
		facts = append(facts, s.Hostname)
	}
	if s.DistroID != "" {
		distro := string(s.DistroID)
		if s.DistroVersion != "" {
			distro += " " + s.DistroVersion
		}
		facts = append(facts, distro)
	}
	if s.KernelVersion != "" {
		facts = append(facts, s.KernelVersion)
	}
	return facts
}

// tryExploit runs a single exploit - detection, optional disclosure and, when
// permitted, exploitation - inside a recover so that a panic in one exploit is
// logged and the caller can carry on to the others instead of the whole run
// crashing. It reports whether the system was found vulnerable, and whether a
// shell was successfully obtained (in which case the caller should stop).
func tryExploit(ctx context.Context, exploit exploits.Registration, localState *state.State, baseLog logger.Logger) (vulnerable, done bool) {
	defer func() {
		if r := recover(); r != nil {
			baseLog.WithTitle(exploit.Name).Error("Recovered from panic: %v", r)
			vulnerable = false
			done = false
		}
	}()

	exploitLogger := baseLog.WithTitle(exploit.Name)
	if !exploit.Vulnerability.IsVulnerable(ctx, localState, exploitLogger) {
		if exploitName != "" {
			exploitLogger.Step("Not vulnerable to '%s'.", exploit.Name)
		}
		return false, false
	}
	if disclosure, ok := exploit.Vulnerability.(exploits.Disclosure); ok {
		if err := disclosure.Disclose(ctx, localState, exploitLogger); err != nil {
			exploitLogger.Error("Disclosure failed: %s", err)
		}
	}
	if _, ok := exploit.Vulnerability.(exploits.ShellDropper); ok {
		if !hardenAdvice && !checkOnly && !jsonOutput && (runAnyExploit || exploitName == exploit.Name) {
			if exploitShell(ctx, exploit, localState, exploitLogger) {
				return true, true
			}
			baseLog.Step("Continuing to look for opportunities.")
			return false, false
		}
	} else if exploitName != "" {
		exploitLogger.Detail("No local exploit available.")
	}
	return true, false
}

// exploitShell runs an exploit's shell, logging the step, and reports whether a
// root shell was obtained. Shared by the --exploit/--any and interactive paths.
func exploitShell(ctx context.Context, reg exploits.Registration, s *state.State, log logger.Logger) bool {
	sheller, ok := reg.Vulnerability.(exploits.ShellDropper)
	if !ok {
		return false
	}
	log.Detail("Exploiting...")
	if err := sheller.Shell(ctx, s, log); err != nil {
		log.Error("Exploit failed: %s", err)
		return false
	}
	log.Success("Done.")
	return true
}

// printAdvice prints hardening advice for each discovered vulnerability that
// provides it (the --harden path). It never exploits anything.
func printAdvice(regs []exploits.Registration, baseLog logger.Logger) {
	type adviceItem struct{ name, text string }
	var items []adviceItem
	for _, reg := range regs {
		advisor, ok := reg.Vulnerability.(exploits.Advisor)
		if !ok {
			continue
		}
		if text := advisor.Advice(); text != "" {
			items = append(items, adviceItem{name: reg.Name, text: text})
		}
	}

	if len(items) == 0 {
		baseLog.Step("No hardening advice available for the findings.")
		return
	}

	baseLog.Heading("Hardening Advice")
	for _, item := range items {
		baseLog.Advice(item.name, item.text)
	}
}

func shouldSkip(id string) bool {
	for _, skip := range skipExploits {
		if skip == id {
			return true
		}
	}
	return false
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
