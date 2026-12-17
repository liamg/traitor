package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/liamg/traitor/pkg/exploits"
	"github.com/liamg/traitor/pkg/state"
)

// jsonFinding is one discovered weakness in machine-readable form.
type jsonFinding struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Exploitable bool   `json:"exploitable"`
	Advice      string `json:"advice,omitempty"`
}

// jsonReport is the document emitted by --json.
type jsonReport struct {
	Hostname string        `json:"hostname,omitempty"`
	Distro   string        `json:"distro,omitempty"`
	Kernel   string        `json:"kernel,omitempty"`
	Checked  int           `json:"checked"`
	Findings []jsonFinding `json:"findings"`
}

// buildReport turns the vulnerable registrations into a JSON report.
func buildReport(s *state.State, checked int, vulnRegs []exploits.Registration) jsonReport {
	rep := jsonReport{
		Hostname: s.Hostname,
		Kernel:   strings.TrimSpace(s.KernelVersion),
		Checked:  checked,
		Findings: []jsonFinding{},
	}
	if s.DistroID != "" {
		rep.Distro = string(s.DistroID)
		if s.DistroVersion != "" {
			rep.Distro += " " + s.DistroVersion
		}
	}
	for _, reg := range vulnRegs {
		f := jsonFinding{Name: reg.Name}
		if cat, _, ok := strings.Cut(reg.Name, ":"); ok {
			f.Category = cat
		}
		if _, ok := reg.Vulnerability.(exploits.ShellDropper); ok {
			f.Exploitable = true
		}
		// Advice is read via a structural interface so this compiles whether or
		// not the Advisor interface is present; it stays empty until modules
		// provide advice.
		if adv, ok := reg.Vulnerability.(interface{ Advice() string }); ok {
			f.Advice = adv.Advice()
		}
		rep.Findings = append(rep.Findings, f)
	}
	return rep
}

// emitJSON writes the report as indented JSON to stdout.
func emitJSON(rep jsonReport) {
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return
	}
	fmt.Println(string(data))
}
