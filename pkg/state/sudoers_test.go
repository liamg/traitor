package state

import "testing"

const host = "box"

func TestParseSudoersOutput(t *testing.T) {
	tests := []struct {
		name         string
		output       string
		wantTargetPw bool
		wantEntries  int
	}{
		{
			name: "nopasswd all",
			output: `User alice may run the following commands on box:
    (ALL) NOPASSWD: ALL`,
			wantEntries: 1,
		},
		{
			name: "wheel nopasswd granted",
			output: `Matching Defaults entries for alice on box:
    env_reset, mail_badpass

User alice may run the following commands on box:
    (ALL : ALL) NOPASSWD: ALL`,
			wantEntries: 1,
		},
		{
			name: "no privileges",
			output: `User alice is not allowed to run sudo on box.`,
			wantEntries: 0,
		},
		{
			name: "targetpw default",
			output: `Matching Defaults entries for alice on box:
    env_reset, mail_badpass, targetpw

User alice may run the following commands on box:
    (ALL : ALL) ALL`,
			wantTargetPw: true,
			wantEntries:  1,
		},
		{
			name: "negated targetpw is not set",
			output: `Matching Defaults entries for alice on box:
    env_reset, !targetpw

User alice may run the following commands on box:
    (ALL) ALL`,
			wantTargetPw: false,
			wantEntries:  1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			entries, targetPw := parseSudoersOutput(test.output, host)
			if targetPw != test.wantTargetPw {
				t.Errorf("targetPw: got %v, want %v", targetPw, test.wantTargetPw)
			}
			if len(entries) != test.wantEntries {
				t.Errorf("entries: got %d, want %d", len(entries), test.wantEntries)
			}
		})
	}
}

// A password-required sudo entry must not count as exploitable once targetpw is
// in effect, because sudo then wants the target user's password, not ours.
func TestTargetPwHidesPasswordEntries(t *testing.T) {
	output := `Matching Defaults entries for alice on box:
    env_reset, targetpw

User alice may run the following commands on box:
    (ALL : ALL) ALL`

	entries, targetPw := parseSudoersOutput(output, host)
	if !targetPw {
		t.Fatal("expected targetpw to be detected")
	}

	// hasPasswd gated on !targetPw, as the detector does.
	if _, err := entries.GetEntryForBinary("gcc", true && !targetPw); err == nil {
		t.Error("password-required entry should not be exploitable under targetpw")
	}

	// Without targetpw the same entry is exploitable with a password.
	if _, err := entries.GetEntryForBinary("gcc", true); err != nil {
		t.Error("password-required entry should be exploitable with a password")
	}
}

// A NOPASSWD grant stays exploitable with no password; removing the grant
// leaves nothing to find (the #30 false positive cannot recur).
func TestNoPasswdEntryExploitable(t *testing.T) {
	granted, _ := parseSudoersOutput(`User alice may run the following commands on box:
    (ALL) NOPASSWD: ALL`, host)
	if _, err := granted.GetEntryForBinary("gcc", false); err != nil {
		t.Error("NOPASSWD entry should be exploitable without a password")
	}

	revoked, _ := parseSudoersOutput(`User alice is not allowed to run sudo on box.`, host)
	if _, err := revoked.GetEntryForBinary("gcc", false); err == nil {
		t.Error("no grant should mean nothing is exploitable")
	}
}
