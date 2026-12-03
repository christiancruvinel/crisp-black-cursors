package scheme

import (
	"strings"
	"testing"
)

func testScheme() Scheme {
	files := map[string]string{}
	for _, r := range Roles {
		files[r.Reg] = "Test " + r.Reg + ".cur"
	}
	files["Wait"] = "Test Wait.ani"
	return Scheme{Name: "Test Scheme", Folder: "Test Scheme", Files: files}
}

func TestRoles(t *testing.T) {
	if len(Roles) != 17 {
		t.Fatalf("%d roles", len(Roles))
	}
	want := "Arrow Help AppStarting Wait Crosshair IBeam NWPen No SizeNS SizeWE SizeNWSE SizeNESW SizeAll UpArrow Hand Pin Person"
	var got []string
	seen := map[string]bool{}
	for _, r := range Roles {
		got = append(got, r.Reg)
		if r.Label == "" || seen[r.Reg] {
			t.Errorf("bad role %+v", r)
		}
		seen[r.Reg] = true
	}
	if strings.Join(got, " ") != want {
		t.Errorf("order %v", got)
	}
	if Roles[3].Label != "Busy" || Roles[16].Label != "Person Select" {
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
	// The registered value lists all 17 paths in role order.
	var reg string
	for _, l := range strings.Split(inf, "\r\n") {
		if strings.HasPrefix(l, `HKCU,"Control Panel\Cursors\Schemes"`) {
			reg = l
		}
	}
	if reg == "" {
		t.Fatal("no scheme registration line")
	}
	val := reg[strings.LastIndex(reg, `,"`)+2 : len(reg)-1]
	parts := strings.Split(val, ",")
	if len(parts) != 17 {
		t.Fatalf("%d paths", len(parts))
	}
	for i, r := range Roles {
		if want := `%10%\%CUR_DIR%\%` + r.Reg + `%`; parts[i] != want {
			t.Errorf("path %d = %q, want %q", i, parts[i], want)
		}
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
	delete(s.Files, "Person")
	if _, err := s.INF(); err == nil || !strings.Contains(err.Error(), "Person") {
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
}

func TestPowerShell(t *testing.T) {
	s := testScheme()
	s.Name = "Posy's Test"
	for name, ps := range map[string]string{"install": s.InstallPS1(), "uninstall": s.UninstallPS1()} {
		if strings.Contains(strings.ReplaceAll(ps, "\r\n", ""), "\n") {
			t.Errorf("%s: bare LF", name)
		}
		for _, r := range Roles {
			if !strings.Contains(ps, "'"+r.Reg+"'") {
				t.Errorf("%s: role %s missing", name, r.Reg)
			}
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
	// The registry gets full paths into the folder the files were copied to,
	// for every role and for the scheme list. A path written with
	// %LOCALAPPDATA% loads when it is applied but not at sign-in, where
	// Windows expands it in a system process.
	for _, want := range []string{
		"\r\n$target = Join-Path $env:LOCALAPPDATA (Join-Path 'Cursors' $folder)\r\n",
		"\r\n    $value = Join-Path $target $r[2]\r\n",
		"\r\n    New-ItemProperty -Path $key -Name $r[0] -Value $value -PropertyType ExpandString -Force | Out-Null\r\n    $paths += $value\r\n",
		"\r\nNew-ItemProperty -Path $schemesKey -Name $schemeName -Value ($paths -join ',') -PropertyType ExpandString -Force | Out-Null\r\n",
	} {
		if !strings.Contains(in, want) {
			t.Errorf("install does not write full paths: lacks %q", strings.TrimSpace(want))
		}
	}
	for _, l := range strings.Split(in, "\r\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "#") && strings.Contains(l, "%") {
			t.Errorf("install has a %% outside a comment, which could put a variable into a path: %q", l)
		}
	}
	// Mouse Properties splits the scheme list on commas.
	if !strings.Contains(in, "\r\nif ($target.Contains(',')) {\r\n    throw (") ||
		strings.Index(in, "$target.Contains(',')") > strings.Index(in, "Copy-Item") {
		t.Error("install does not refuse a folder path with a comma before copying")
	}
	un := s.UninstallPS1()
	if !strings.Contains(in, "if (-not (Test-Path -LiteralPath $schemesKey)) { New-Item -Path $schemesKey | Out-Null }") {
		t.Error("install does not create a missing Schemes key")
	}
	if strings.Contains(in, "New-Item -Path $schemesKey -Force") || strings.Contains(un0(s), "New-Item -Force") {
		t.Error("must not recreate existing registry keys with -Force")
	}
	for _, want := range []string{"'Windows Aero'", "@main.cpl,-1020", "aero_busy.ani", "aero_person.cur", "ExpandEnvironmentVariables", "OrdinalIgnoreCase", "$fields.Count -ge 17"} {
		if !strings.Contains(s.UninstallPS1(), want) {
			t.Errorf("uninstall lacks %q", want)
		}
	}
	for _, want := range []string{"Remove-ItemProperty", "Remove-Item", "-Value 2"} {
		if !strings.Contains(un, want) {
			t.Errorf("uninstall lacks %q", want)
		}
	}
}

func un0(s Scheme) string { return s.InstallPS1() + s.UninstallPS1() }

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
