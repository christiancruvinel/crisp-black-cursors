package scheme

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func testScheme() Scheme {
	files := map[string]string{}
	for _, r := range Roles {
		files[r.Reg] = "Test " + r.Reg + ".cur"
	}
	files["Wait"] = "Test Wait.ani"
	return Scheme{Name: "Test Scheme", Folder: "Test Scheme", Files: files, Retired: []string{"Old Pin.cur", "Old Person.cur"}}
}

// The scheme string holds 17 roles: the 15 a scheme draws, then the two
// Windows draws itself.
func TestRoles(t *testing.T) {
	if len(Roles) != 15 || len(WindowsRoles) != 2 {
		t.Fatalf("%d roles and %d left to Windows", len(Roles), len(WindowsRoles))
	}
	want := "Arrow Help AppStarting Wait Crosshair IBeam NWPen No SizeNS SizeWE SizeNWSE SizeNESW SizeAll UpArrow Hand Pin Person"
	var got []string
	seen := map[string]bool{}
	for _, r := range append(Roles[:len(Roles):len(Roles)], WindowsRoles...) {
		got = append(got, r.Reg)
		if r.Label == "" || seen[r.Reg] {
			t.Errorf("bad role %+v", r)
		}
		seen[r.Reg] = true
	}
	if strings.Join(got, " ") != want {
		t.Errorf("order %v", got)
	}
	if Roles[3].Label != "Busy" || Roles[14].Label != "Link Select" ||
		WindowsRoles[0].Label != "Location Select" || WindowsRoles[1].Label != "Person Select" {
		t.Error("labels")
	}
}

func TestINF(t *testing.T) {
	s := testScheme()
	inf, err := s.INF()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ReplaceAll(inf, "\r\n", ""), "\n") {
		t.Error("bare LF in INF")
	}
	for _, line := range strings.Split(strings.TrimSuffix(inf, "\r\n"), "\r\n") {
		for i := 0; i < len(line); i++ {
			if line[i] > 0x7e {
				t.Fatalf("non-ASCII in %q", line)
			}
		}
	}
	for _, r := range Roles {
		if !strings.Contains(inf, r.Reg+" ") || !strings.Contains(inf, `"`+s.Files[r.Reg]+`"`) {
			t.Errorf("role %s missing from Strings", r.Reg)
		}
	}
	// The registered value lists the 15 paths in role order, then leaves
	// Location Select and Person Select empty: 17 fields, as Windows' own
	// schemes have.
	const regStart = `HKCU,"Control Panel\Cursors\Schemes","%SCHEME_NAME%",,"`
	var reg string
	for _, l := range strings.Split(inf, "\r\n") {
		if strings.HasPrefix(l, regStart) {
			reg = l
		}
	}
	if reg == "" || !strings.HasSuffix(reg, `"`) {
		t.Fatalf("no scheme registration line, or it is not quoted: %q", reg)
	}
	val := reg[len(regStart) : len(reg)-1]
	parts := strings.Split(val, ",")
	if len(parts) != 17 {
		t.Fatalf("%d paths", len(parts))
	}
	for i, r := range Roles {
		if want := `%10%\%CUR_DIR%\%` + r.Reg + `%`; parts[i] != want {
			t.Errorf("path %d = %q, want %q", i, parts[i], want)
		}
	}
	if !strings.HasSuffix(val, `%Hand%,,`) {
		t.Errorf("scheme list %q does not end with two empty fields", val)
	}
	for _, want := range []string{
		`signature="$CHICAGO$"`,
		`CUR_DIR       = "Cursors\Test Scheme"`,
		`SCHEME_NAME   = "Test Scheme"`,
		`Scheme.Cur = 10,"%CUR_DIR%"`,
		`"%SCHEME_NAME%"`,
	} {
		if !strings.Contains(inf, want) {
			t.Errorf("INF lacks %q", want)
		}
	}
}

func TestINFErrors(t *testing.T) {
	s := testScheme()
	delete(s.Files, "Hand")
	if _, err := s.INF(); err == nil || !strings.Contains(err.Error(), "Hand") {
		t.Errorf("missing role: %v", err)
	}
	s = testScheme()
	s.Files["Hand"] = "café.cur"
	if _, err := s.INF(); err == nil {
		t.Error("non-ASCII file name accepted")
	}
	s = testScheme()
	s.Name = ""
	if _, err := s.INF(); err == nil {
		t.Error("empty name accepted")
	}
	// Mouse Properties splits the scheme list on commas.
	s = testScheme()
	s.Folder = "Test, Scheme"
	if _, err := s.INF(); err == nil {
		t.Error("folder with a comma accepted")
	}
}

func TestPowerShell(t *testing.T) {
	s := testScheme()
	s.Name = "Posy's Test"
	for name, ps := range map[string]string{"install": s.InstallPS1(), "uninstall": s.UninstallPS1()} {
		if strings.Contains(strings.ReplaceAll(ps, "\r\n", ""), "\n") {
			t.Errorf("%s: bare LF", name)
		}
		for _, r := range append(Roles[:len(Roles):len(Roles)], WindowsRoles...) {
			if !strings.Contains(ps, "'"+r.Reg+"'") {
				t.Errorf("%s: role %s missing", name, r.Reg)
			}
		}
		// Both delete the files earlier versions installed: from the
		// Windows folder, and through Remove-CursorFiles from any folder.
		if !strings.Contains(ps, "\r\n$retired = @('Old Pin.cur', 'Old Person.cur')\r\n") ||
			!strings.Contains(ps, "\r\n    $names = @($retired)\r\n    foreach ($r in $roles) { $names += $r[2] }\r\n") {
			t.Errorf("%s: does not delete the retired files", name)
		}
		if !strings.Contains(ps, `$schemeName = 'Posy''s Test'`) {
			t.Errorf("%s: scheme name not quoted", name)
		}
		for _, bad := range []string{"&&", "??", "||"} {
			if strings.Contains(ps, bad) {
				t.Errorf("%s: contains %q", name, bad)
			}
		}
		if !strings.Contains(ps, "SystemParametersInfo(0x57, 0, [IntPtr]::Zero, 3)") {
			t.Errorf("%s: no SPI_SETCURSORS call", name)
		}
	}
	in := s.InstallPS1()
	for _, r := range Roles {
		if !strings.Contains(in, "'"+s.Files[r.Reg]+"'") {
			t.Errorf("install lacks file for %s", r.Reg)
		}
	}
	for _, want := range []string{"ExpandString", "Scheme Source", `Control Panel\Cursors`, `\Schemes`} {
		if !strings.Contains(in, want) {
			t.Errorf("install lacks %q", want)
		}
	}
	// Location Select and Person Select are left empty, live and in the
	// scheme list, so neither points at a file an earlier version left. The
	// copy deletes those files, and a copy that still has one is not done.
	for _, want := range []string{
		"\r\nforeach ($w in $windowsRoles) {\r\n    New-ItemProperty -Path $key -Name $w[0] -Value '' -PropertyType ExpandString -Force | Out-Null\r\n    $paths += ''\r\n",
		"\r\n    foreach ($n in $retired) {\r\n        $f = Join-Path $target $n\r\n        if (Test-Path -LiteralPath $f) { Remove-Item -LiteralPath $f -Force }\r\n    }\r\n}\r\n",
		"\r\n    foreach ($n in $retired) {\r\n        if (Test-Path -LiteralPath (Join-Path $target $n)) { return $false }\r\n    }\r\n    return $true\r\n}\r\n",
	} {
		if !strings.Contains(in, want) {
			t.Errorf("install does not retire Location Select and Person Select: lacks %q", strings.TrimSpace(want))
		}
	}
	if strings.Index(in, "$paths += ''") > strings.Index(in, "($paths -join ',')") {
		t.Error("install registers the scheme before the empty fields")
	}
	// The files go to the Windows Cursors folder and the registry names them
	// through %SystemRoot%, for every role and for the scheme list. Windows
	// loads the cursors at sign-in in winlogon.exe, which left version 1.0's
	// %LOCALAPPDATA% unexpanded, so Windows showed its own cursors after every
	// restart.
	regFolder := `$regFolder = '%SystemRoot%\Cursors\' + $folder`
	for _, want := range []string{
		"\r\n$target = Join-Path $env:SystemRoot (Join-Path 'Cursors' $folder)\r\n",
		"\r\n" + regFolder + "\r\n",
		"\r\n    $value = $regFolder + '\\' + $r[2]\r\n",
		"\r\n    New-ItemProperty -Path $key -Name $r[0] -Value $value -PropertyType ExpandString -Force | Out-Null\r\n    $paths += $value\r\n",
		"\r\nNew-ItemProperty -Path $schemesKey -Name $schemeName -Value ($paths -join ',') -PropertyType ExpandString -Force | Out-Null\r\n",
	} {
		if !strings.Contains(in, want) {
			t.Errorf("install does not point the registry at the Windows Cursors folder: lacks %q", strings.TrimSpace(want))
		}
	}
	for _, l := range strings.Split(in, "\r\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "#") && strings.Contains(l, "%") && l != regFolder {
			t.Errorf("install has a %% outside a comment and the %%SystemRoot%% line, which could put a user's variable into a path: %q", l)
		}
	}
	// AppData is only where earlier versions left a copy to clean up, after
	// the new scheme is applied.
	if i := strings.Index(in, "$env:LOCALAPPDATA"); i < strings.Index(in, "SystemParametersInfo(0x57") {
		t.Error("install uses LOCALAPPDATA before the scheme is applied")
	}
	un := s.UninstallPS1()
	// Only the file work runs elevated. The first, unelevated run writes the
	// registry, so the cursors change for the user who ran the script even
	// when another account's password allows the elevation.
	for name, c := range map[string]struct{ ps, sw, work string }{
		"install":   {in, "CopyOnly", "Copy-Cursors"},
		"uninstall": {un, "FilesOnly", "Remove-CursorFiles $target"},
	} {
		lines := strings.Split(c.ps, "\r\n")
		var first string
		for _, l := range lines {
			if l != "" && !strings.HasPrefix(l, "#") {
				first = l
				break
			}
		}
		if first != "param([switch]$"+c.sw+", [string]$Log)" {
			t.Errorf("%s: first statement %q, want the %s switch and the log", name, first, c.sw)
		}
		block := "\r\nif ($" + c.sw + ") {\r\n"
		start := strings.Index(c.ps, block)
		end := strings.Index(c.ps[start+1:], "\r\n}\r\n") + start + 1
		if start < 0 || end < start {
			t.Errorf("%s: no %s block", name, c.sw)
			continue
		}
		body := c.ps[start:end]
		if strings.Contains(body, "HKCU:") || strings.Contains(body, "ItemProperty") || !strings.Contains(body, c.work) ||
			!strings.HasSuffix(body, "\r\n    exit 0") {
			t.Errorf("%s: the elevated run must do the file work and exit before any registry write:\n%s", name, body)
		}
		// It has no window, so its error goes to the log, and it fails.
		if !strings.Contains(body, "\r\n    } catch {\r\n        if ($Log) { Set-Content -LiteralPath $Log -Value ([string]$_) }\r\n        exit 1\r\n    }\r\n") {
			t.Errorf("%s: the elevated run does not log its error and fail:\n%s", name, body)
		}
		if strings.Index(c.ps, "HKCU:") < end {
			t.Errorf("%s: a registry write comes before the elevated run exits", name)
		}
		// -Wait matters: the result is checked right after.
		elevate := `-ArgumentList ('-NoProfile -ExecutionPolicy Bypass -File "' + $self + '" -` + c.sw + ` -Log "' + $log + '"') -Verb RunAs -WindowStyle Hidden -Wait` + "\r\n"
		if !strings.Contains(c.ps, elevate) || !strings.Contains(c.ps, "\r\n$self = $MyInvocation.MyCommand.Path\r\n") {
			t.Errorf("%s: does not run itself elevated with -%s and wait", name, c.sw)
		}
		// The first run prints what the elevated run logged.
		if !strings.Contains(c.ps, "$why = ([string](Get-Content -LiteralPath $log -Raw)).Trim()") ||
			strings.Index(c.ps, "-Verb RunAs") > strings.Index(c.ps, "Get-Content -LiteralPath $log") {
			t.Errorf("%s: does not read the elevated run's log", name)
		}
		if strings.Count(c.ps, "-Verb RunAs") != 1 || !strings.Contains(c.ps, "if ("+psIsAdmin+") {") {
			t.Errorf("%s: elevates more than once, or even when it already is", name)
		}
	}
	// The copy is checked against the files next to the script before
	// anything in the registry changes.
	if i := strings.LastIndex(in, "if (-not (Test-Copied)) {"); i < 0 || i > strings.Index(in, "$key = 'HKCU:") {
		t.Error("install does not check the copy before writing the registry")
	}
	// Uninstall fails, rather than says it removed the scheme, while its
	// files are still in the Windows folder.
	if i := strings.Index(un, "\r\n    if (Test-Present) {\r\n        if (-not $why) { $why = 'Windows gave no reason.' }\r\n        throw ($schemeName + "); i < strings.Index(un, "-Verb RunAs") {
		t.Error("uninstall does not fail when the files stay in the Windows folder")
	}
	// Uninstall finds the scheme in use from either folder, and deletes
	// files only by name.
	for _, want := range []string{
		"$old = Join-Path $env:LOCALAPPDATA (Join-Path 'Cursors' $folder)",
		`$prefixes = @($target.TrimEnd('\') + '\')`,
		`if ($old) { $prefixes += $old.TrimEnd('\') + '\' }`,
		"Remove-CursorFiles $old",
	} {
		if !strings.Contains(un, want) {
			t.Errorf("uninstall lacks %q", want)
		}
	}
	for name, ps := range map[string]string{"install": in, "uninstall": un} {
		if strings.Contains(ps, "-Recurse") {
			t.Errorf("%s: deletes a folder with whatever is in it", name)
		}
	}
	if !strings.Contains(in, "if (-not (Test-Path -LiteralPath $schemesKey)) { New-Item -Path $schemesKey | Out-Null }") {
		t.Error("install does not create a missing Schemes key")
	}
	if strings.Contains(in, "New-Item -Path $schemesKey -Force") || strings.Contains(un0(s), "New-Item -Force") {
		t.Error("must not recreate existing registry keys with -Force")
	}
	for _, want := range []string{"'Windows Aero'", "@main.cpl,-1020", "aero_busy.ani", "aero_person.cur", "ExpandEnvironmentVariables", "OrdinalIgnoreCase"} {
		if !strings.Contains(s.UninstallPS1(), want) {
			t.Errorf("uninstall lacks %q", want)
		}
	}
	// Uninstall checks and restores all 17 roles, Location Select and Person
	// Select too, which earlier versions set; and it is not done while a
	// retired file is still in the Windows folder.
	for _, want := range []string{
		"\r\n$allRoles = $roles + $windowsRoles\r\n",
		"\r\nforeach ($r in $allRoles) {\r\n    $v = $props.($r[0])\r\n",
		"\r\n        if ($fields.Count -ge $allRoles.Count) { $defaults = $fields[0..($allRoles.Count - 1)] }\r\n",
		"\r\n    for ($i = 0; $i -lt $allRoles.Count; $i++) {\r\n        New-ItemProperty -Path $key -Name $allRoles[$i][0] -Value ([string]$defaults[$i]) -PropertyType ExpandString -Force | Out-Null\r\n",
		"\r\n    foreach ($n in $retired) {\r\n        if (Test-Path -LiteralPath (Join-Path $target $n)) { return $true }\r\n    }\r\n    return $false\r\n}\r\n",
	} {
		if !strings.Contains(un, want) {
			t.Errorf("uninstall does not cover all 17 roles and the retired files: lacks %q", strings.TrimSpace(want))
		}
	}
	if n := strings.Count(un[strings.Index(un, "$fallback = @("):strings.Index(un, "$defaults = $fallback")], `%SystemRoot%\cursors\`); n != 15 {
		// 17 roles, two of them (Crosshair, IBeam) empty in Windows Aero.
		t.Errorf("uninstall's fallback names %d Aero files, want 15", n)
	}
	for _, want := range []string{"Remove-ItemProperty", "Remove-Item", "-Value 2"} {
		if !strings.Contains(un, want) {
			t.Errorf("uninstall lacks %q", want)
		}
	}
}

func un0(s Scheme) string { return s.InstallPS1() + s.UninstallPS1() }

// TestPowerShellParses runs Windows PowerShell's own parser over both
// scripts, so a syntax error fails here and not on someone's PC. It runs
// nothing in them.
func TestPowerShellParses(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("needs Windows PowerShell")
	}
	ps := filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`)
	if _, err := os.Stat(ps); err != nil {
		t.Skip("no Windows PowerShell:", err)
	}
	s := testScheme()
	s.Name = "Posy's Test"
	dir := t.TempDir()
	var quoted []string
	for name, text := range map[string]string{"install.ps1": s.InstallPS1(), "uninstall.ps1": s.UninstallPS1()} {
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		quoted = append(quoted, psq(f))
	}
	script := "foreach ($f in @(" + strings.Join(quoted, ", ") + ")) { $tokens = $null; $errors = $null; " +
		"[void][System.Management.Automation.Language.Parser]::ParseFile($f, [ref]$tokens, [ref]$errors); " +
		"foreach ($e in $errors) { $f + ': ' + $e } }"
	out, err := exec.Command(ps, "-NoProfile", "-NonInteractive", "-Command", script).CombinedOutput()
	if err != nil || len(strings.TrimSpace(string(out))) > 0 {
		t.Errorf("PowerShell does not parse the scripts (%v):\n%s", err, out)
	}
}

// checkText fails on a bare LF or a non-ASCII byte: batch files and the
// how-to are read by cmd.exe and Notepad on any code page.
func checkText(t *testing.T, name, text string) []string {
	t.Helper()
	if strings.Contains(strings.ReplaceAll(text, "\r\n", ""), "\n") {
		t.Errorf("%s: bare LF", name)
	}
	ls := strings.Split(strings.TrimSuffix(text, "\r\n"), "\r\n")
	for _, l := range ls {
		for i := 0; i < len(l); i++ {
			if l[i] < 0x20 || l[i] > 0x7e {
				t.Errorf("%s: control or non-ASCII byte in %q", name, l)
				break
			}
		}
	}
	return ls
}

func TestCmd(t *testing.T) {
	s := testScheme()
	in, err := s.InstallCmd()
	if err != nil {
		t.Fatal(err)
	}
	un, err := s.UninstallCmd()
	if err != nil {
		t.Fatal(err)
	}
	if s.InstallCmdFile() != "Install Test Scheme.cmd" || s.UninstallCmdFile() != "Uninstall Test Scheme.cmd" {
		t.Errorf("file names %q, %q", s.InstallCmdFile(), s.UninstallCmdFile())
	}
	for name, c := range map[string]string{"install": in, "uninstall": un} {
		ls := checkText(t, name, c)
		if ls[0] != "@echo off" {
			t.Errorf("%s: first line %q", name, ls[0])
		}
		// %~dp0 and exit /b need command extensions on, whatever the registry says.
		if !strings.Contains(c, "\r\nsetlocal EnableExtensions DisableDelayedExpansion\r\n") {
			t.Errorf("%s: setlocal does not turn on extensions", name)
		}
		// Any exit code but 0 fails, negative ones included.
		if !strings.Contains(c, "\r\nif errorlevel 1 goto failed\r\nif not errorlevel 0 goto failed\r\n") {
			t.Errorf("%s: a failing exit code can read as success", name)
		}
		// Every goto has its label, and every run ends after a pause.
		for _, l := range ls {
			if i := strings.Index(l, "goto "); i >= 0 {
				if label := l[i+len("goto "):]; !strings.Contains(c, "\r\n:"+label+"\r\n") {
					t.Errorf("%s: no label for %q", name, l)
				}
			}
		}
		if n := strings.Count(c, "\r\npause\r\nexit /b "); n != 3 {
			t.Errorf("%s: %d exits after a pause, want 3", name, n)
		}
		if strings.Count(c, "exit /b") != 3 {
			t.Errorf("%s: an exit without a pause", name)
		}
	}
	for _, want := range []string{
		`if not exist "%~dp0install.ps1" goto notextracted`,
		`if not exist "%~dp0Test Arrow.cur" goto notextracted`,
		`"%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1"`,
		"if errorlevel 1 goto failed",
		"echo Test Scheme is installed and in use.",
	} {
		if !strings.Contains(in, want) {
			t.Errorf("install lacks %q", want)
		}
	}
	for _, want := range []string{
		`if not exist "%~dp0uninstall.ps1" goto notextracted`,
		`-ExecutionPolicy Bypass -File "%~dp0uninstall.ps1"`,
		"if errorlevel 1 goto failed",
		"echo Test Scheme is removed.",
	} {
		if !strings.Contains(un, want) {
			t.Errorf("uninstall lacks %q", want)
		}
	}
	// Removing needs no cursor files, only the script.
	if strings.Contains(un, ".cur") || strings.Count(un, "if not exist") != 1 {
		t.Error("uninstall checks for files it does not need")
	}
}

func TestCmdErrors(t *testing.T) {
	for _, bad := range []string{"A&B", "100%", `Say "hi"`, "Café", "a/b", "Up!", ""} {
		s := testScheme()
		s.Name = bad
		if _, err := s.InstallCmd(); err == nil {
			t.Errorf("install accepted name %q", bad)
		}
		if _, err := s.UninstallCmd(); err == nil {
			t.Errorf("uninstall accepted name %q", bad)
		}
	}
	s := testScheme()
	s.Files["Arrow"] = "50%.cur"
	if _, err := s.InstallCmd(); err == nil {
		t.Error("install accepted a % in a file name")
	}
	delete(s.Files, "Arrow")
	if _, err := s.InstallCmd(); err == nil {
		t.Error("install accepted a missing Arrow file")
	}
}

func TestHowTo(t *testing.T) {
	s := testScheme()
	h := s.HowTo("License: MIT.", "Source: https://example.com/test")
	checkText(t, "how-to", h)
	for _, want := range []string{
		"Extract All",
		`double-click "Install Test Scheme"`,
		`Double-click "Uninstall Test Scheme"`,
		"install.inf", "install.ps1", "uninstall.ps1", "main.cpl",
		`C:\Windows\Cursors\Test Scheme`,
		"Location Select and Person Select keep the Windows look",
	} {
		if !strings.Contains(h, want) {
			t.Errorf("how-to lacks %q", want)
		}
	}
	if !strings.HasSuffix(h, "\r\n\r\nLicense: MIT.\r\nSource: https://example.com/test\r\n") {
		t.Error("footer missing or not set apart")
	}
	if bare := s.HowTo(); strings.HasSuffix(bare, "\r\n\r\n") || !strings.HasSuffix(bare, "change them.\r\n") {
		t.Error("how-to without a footer ends badly")
	}
}
