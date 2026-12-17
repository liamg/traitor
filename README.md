<p align="center">
  <img src="logo.png" alt="Traitor" width="440">
</p>

<p align="center">Automatically exploit low-hanging fruit to pop a root shell. Linux privilege escalation made easy!</p>

Traitor packages up a bunch of methods to exploit local misconfigurations and vulnerabilities in order to pop a root shell:

- 🐚 Nearly all of [GTFOBins](https://gtfobins.github.io/) (via `sudo`, `SUID` binaries, and file `capabilities`)
- 📝 Writable privilege files (`/etc/passwd`, `/etc/shadow`) and a writable `docker.sock`
- 👥 Dangerous group membership (`disk`, `lxd`)
- 🔎 Informational enumeration: writable `$PATH` entries, NFS `no_root_squash`, readable secrets (SSH keys, `/etc/shadow`), writable `cron`/`systemd` units, and unusual SUID binaries
- 🥪 `doas`/`opendoas` rules that grant a root shell
- 🐧 CVE-2026-145930 (Dirty Wrap)
- 🥪 CVE-2025-32463 (sudo chroot)
- 🐧 CVE-2023-2640 (GameOver(lay))
- 🥪 CVE-2023-22809 (sudoedit)
- 🐧 CVE-2022-0847 (Dirty Pipe)
- 🪪 CVE-2021-4034 (PwnKit)
- 🪪 CVE-2021-3560 (polkit auth bypass)
- 🐧 CVE-2016-5195 (Dirty COW)
- 📡 CVE-2022-29799 / CVE-2022-29800 (Nimbuspwn)

![Demo](demo.gif)

It'll exploit most sudo privileges listed in GTFOBins to pop a root shell, as well as a long list of common misconfigurations (SUID binaries, file capabilities, writable auth files, dangerous group membership) and recent local privilege escalations such as Dirty Wrap (CVE-2026-145930). More routes to root will be added over time too.

## Usage

Run with no arguments to find potential vulnerabilities/misconfigurations which could allow privilege escalation. Add the `-p` flag if the current user password is known. The password will be requested if it's needed to analyse sudo permissions etc.

```bash
traitor -p
```

Run with the `-a`/`--any` flag to find potential vulnerabilities, attempting to exploit each, stopping if a root shell is gained. Again, add the `-p` flag if the current user password is known.

```bash
traitor -a -p
```

Run with the `-e`/`--exploit` flag to attempt to exploit a specific vulnerability and gain a root shell.

```bash
traitor -p -e docker:writable-socket
```

Run with the `-H`/`--harden` flag to scan without exploiting anything and instead print hardening advice for each discovered vulnerability. Useful for defenders who want to know how to close the holes traitor finds.

```bash
traitor -H
```

Run with the `-c`/`--check` flag to only report what traitor finds, without ever attempting to exploit anything or prompting you. Add `--json` for machine-readable output, handy for CI or feeding another tool.

```bash
traitor -c            # human-readable, detection only
traitor --json        # machine-readable, detection only
```

## Detection, safety & cleanup

- **Detection is non-destructive and runs first.** A plain `traitor` run only *detects*. It never attempts exploitation unless you ask for it with `-a`/`--any`, `-e`/`--exploit`, or by confirming the interactive prompt. `-c`/`--check`, `--json` and `-H`/`--harden` never exploit at all.
- **Exploits clean up after themselves.** Where an exploit has to change the system (for example briefly writing to `/etc/passwd`), it backs up the original first and restores it when you exit the root shell — and also if traitor is terminated (`SIGTERM`) part way through, so the machine is left as it was found. If a cleanup step can't complete, traitor tells you exactly what to tidy up by hand.
- **Exit codes** (in `-c`/`--check` and `--json` modes): `0` — nothing found; `2` — one or more vulnerabilities found; `1` — traitor itself errored.


## Supported Platforms

Traitor will run on all Unix-like systems, though certain exploits will only function on certain systems.

## Getting Traitor

The quickest way is to grab the right binary for your machine and drop it in the current directory:

```bash
curl -sfL https://raw.githubusercontent.com/liamg/traitor/main/get.sh | sh; ./traitor
```

You can also download a binary directly from the [releases page](https://github.com/liamg/traitor/releases), or build it with Go:

```bash
CGO_ENABLED=0 go install github.com/liamg/traitor/cmd/traitor@latest
```

If the machine you're attempting privesc on cannot reach GitHub to download the binary, and you have no way to upload the binary to the machine over SCP/FTP etc., then you can try base64 encoding the binary on your machine, and echoing the base64 encoded string to `| base64 -d > /tmp/traitor` on the target machine, remembering to `chmod +x` it once it arrives.

## In The News
- 20/06/21: [Console 58](https://console.substack.com/p/console-58) - Awesome newsletter featuring tools and beta releases for developers.
- 28/04/21: [Intigriti Bug Bytes #120](https://blog.intigriti.com/2021/04/28/bug-bytes-120-macos-pwned-homebrew-rce-the-worlds-shortest-backdoor/) - Recommended tools
- 09/03/21: [Hacker News thread](https://news.ycombinator.com/item?id=26224719)
