// Package scheme describes a Windows mouse-cursor scheme (the 17 cursor roles)
// and generates the installers for it: a classic INF, per-user PowerShell
// scripts, double-click batch files that run those scripts, and a how-to.
package scheme

import (
	"fmt"
	"strings"
)

// Role is one cursor role. Reg is the value name under HKCU\Control Panel\Cursors
// and Label is what Mouse Properties calls it.
type Role struct{ Reg, Label string }

// Roles lists the 17 roles in the order of the scheme string stored under
// HKCU\Control Panel\Cursors\Schemes.
var Roles = []Role{
	{"Arrow", "Normal Select"},
	{"Help", "Help Select"},
	{"AppStarting", "Working in Background"},
	{"Wait", "Busy"},
	{"Crosshair", "Precision Select"},
	{"IBeam", "Text Select"},
	{"NWPen", "Handwriting"},
	{"No", "Unavailable"},
	{"SizeNS", "Vertical Resize"},
	{"SizeWE", "Horizontal Resize"},
	{"SizeNWSE", "Diagonal Resize 1"},
	{"SizeNESW", "Diagonal Resize 2"},
	{"SizeAll", "Move"},
	{"UpArrow", "Alternate Select"},
	{"Hand", "Link Select"},
	{"Pin", "Location Select"},
	{"Person", "Person Select"},
}

// Scheme is a named set of cursor files.
type Scheme struct {
	Name   string            // scheme name shown in Mouse Properties
	Folder string            // folder name under the install root
	Files  map[string]string // Role.Reg -> file name
}

const crlf = "\r\n"

// lines joins l with CRLF, normalising any embedded bare LF.
func lines(l ...string) string {
	s := strings.ReplaceAll(strings.Join(l, crlf)+crlf, crlf, "\n")
	return strings.ReplaceAll(s, "\n", crlf)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

// INF returns a right-click-Install INF. It copies the files to
// %10%\Cursors\<Folder> and registers the scheme under
// HKCU\Control Panel\Cursors\Schemes. It does not make the scheme current:
// cursor-pack INFs normally only register the scheme and the user picks it in
// Mouse Properties, and writing the live values from an INF would not apply
// them until the next sign-in anyway.
func (s Scheme) INF() (string, error) {
	if s.Name == "" || s.Folder == "" {
		return "", fmt.Errorf("scheme needs a Name and a Folder")
	}
	for _, v := range []string{s.Name, s.Folder} {
		if !isASCII(v) || strings.ContainsAny(v, "\"%") {
			return "", fmt.Errorf("%q: INF strings must be plain ASCII without quotes or percent signs", v)
		}
	}
	var cur, strs, paths []string
	for _, r := range Roles {
		f := s.Files[r.Reg]
		if f == "" {
			return "", fmt.Errorf("role %s (%s) has no file", r.Reg, r.Label)
		}
		if !isASCII(f) || strings.ContainsAny(f, "\"%,") {
			return "", fmt.Errorf("role %s: file name %q not usable in an INF", r.Reg, f)
		}
		cur = append(cur, "%"+r.Reg+"%")
		strs = append(strs, fmt.Sprintf(`%-13s = "%s"`, r.Reg, f))
		paths = append(paths, `%10%\%CUR_DIR%\%`+r.Reg+`%`)
	}
	var b strings.Builder
	b.WriteString(lines(
		"[Version]",
		`signature="$CHICAGO$"`,
		"",
		"[DefaultInstall]",
		"CopyFiles = Scheme.Cur",
		"AddReg    = Scheme.Reg",
		"",
		"[DestinationDirs]",
		`Scheme.Cur = 10,"%CUR_DIR%"`,
		"",
		"[Scheme.Reg]",
		`HKCU,"Control Panel\Cursors\Schemes","%SCHEME_NAME%",,"`+strings.Join(paths, ",")+`"`,
		"",
		"[Scheme.Cur]",
	))
	b.WriteString(lines(cur...))
	b.WriteString(lines(
		"",
		"[Strings]",
		`CUR_DIR       = "Cursors\`+s.Folder+`"`,
		`SCHEME_NAME   = "`+s.Name+`"`,
	))
	b.WriteString(lines(strs...))
	return b.String(), nil
}

// psq quotes s as a PowerShell single-quoted string.
func psq(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// roleTable renders the role table as PowerShell array entries:
// @(registry name, label, file name).
func (s Scheme) roleTable() string {
	var l []string
	for _, r := range Roles {
		l = append(l, fmt.Sprintf("    @(%s, %s, %s)", psq(r.Reg), psq(r.Label), psq(s.Files[r.Reg])))
	}
	return strings.Join(l, ","+crlf)
}

// psNative declares SystemParametersInfo once per PowerShell session.
const psNative = `if (-not ('CursorKit.Native' -as [type])) {
    Add-Type -Namespace CursorKit -Name Native -MemberDefinition '[DllImport("user32.dll", SetLastError = true)] public static extern bool SystemParametersInfo(uint uiAction, uint uiParam, IntPtr pvParam, uint fWinIni);'
}`

// InstallPS1 returns a per-user (no admin) installer script. Put it in the
// same folder as the cursor files.
//
// The registry gets each file's full path, never %LOCALAPPDATA%: Windows
// loads the cursors at sign-in from a system process, where that variable is
// not the user's folder. A path written with it works when it is applied,
// then falls back to Windows' cursors at every sign-in.
func (s Scheme) InstallPS1() string {
	return lines(
		"# Installs the "+s.Name+" cursor scheme for the current user (no admin needed).",
		`# Copies the cursor files next to this script to %LOCALAPPDATA%\Cursors\`+s.Folder+",",
		"# registers the scheme, and applies it right away. Safe to run repeatedly.",
		"$ErrorActionPreference = 'Stop'",
		"$schemeName = "+psq(s.Name),
		"$folder = "+psq(s.Folder),
		"$roles = @(",
		s.roleTable(),
		")",
		"",
		"$source = $PSScriptRoot",
		"if (-not $source) { $source = Split-Path -Parent $MyInvocation.MyCommand.Path }",
		"$target = Join-Path $env:LOCALAPPDATA (Join-Path 'Cursors' $folder)",
		"# The scheme list is comma-separated, so the full paths written below cannot hold a comma.",
		"if ($target.Contains(',')) {",
		"    throw ('The cursor folder path contains a comma, which the Windows scheme list cannot hold: ' + $target + '. Use install.inf instead: see How to install.')",
		"}",
		"",
		"foreach ($r in $roles) {",
		"    if (-not (Test-Path -LiteralPath (Join-Path $source $r[2]))) {",
		"        throw ('Missing cursor file next to the script: ' + $r[2])",
		"    }",
		"}",
		"",
		"New-Item -ItemType Directory -Force -Path $target | Out-Null",
		"foreach ($r in $roles) {",
		"    Copy-Item -LiteralPath (Join-Path $source $r[2]) -Destination (Join-Path $target $r[2]) -Force",
		"}",
		"Write-Host ('Copied ' + $roles.Count + ' cursor files to ' + $target)",
		"",
		`$key = 'HKCU:\Control Panel\Cursors'`,
		"# Full paths, not %LOCALAPPDATA%: Windows loads the cursors at sign-in from a",
		"# system process, where that variable is not the user's folder, and would",
		"# fall back to its own cursors after every sign-in.",
		"$paths = @()",
		"foreach ($r in $roles) {",
		"    $value = Join-Path $target $r[2]",
		"    New-ItemProperty -Path $key -Name $r[0] -Value $value -PropertyType ExpandString -Force | Out-Null",
		"    $paths += $value",
		"    Write-Host ('  ' + $r[1] + ' (' + $r[0] + ') = ' + $r[2])",
		"}",
		"Set-ItemProperty -Path $key -Name '(default)' -Value $schemeName",
		"New-ItemProperty -Path $key -Name 'Scheme Source' -Value 1 -PropertyType DWord -Force | Out-Null",
		`$schemesKey = $key + '\Schemes'`,
		"# Fresh profiles may lack the Schemes key. Create it only when missing (-Force on an existing key would wipe other schemes).",
		"if (-not (Test-Path -LiteralPath $schemesKey)) { New-Item -Path $schemesKey | Out-Null }",
		`New-ItemProperty -Path $schemesKey -Name $schemeName -Value ($paths -join ',') -PropertyType ExpandString -Force | Out-Null`,
		"Write-Host ('Registered scheme ' + $schemeName)",
		"",
		psNative,
		"# SPI_SETCURSORS = 0x57; SPIF_UPDATEINIFILE | SPIF_SENDCHANGE = 3",
		"[void][CursorKit.Native]::SystemParametersInfo(0x57, 0, [IntPtr]::Zero, 3)",
		"Write-Host 'Applied. Done.'",
	)
}

// UninstallPS1 returns the matching per-user uninstaller. If the scheme is the
// current one it switches back to Windows' default cursors; it then removes the
// scheme entry and the copied files.
func (s Scheme) UninstallPS1() string {
	return lines(
		"# Removes the "+s.Name+" cursor scheme for the current user. Safe to run repeatedly.",
		"$ErrorActionPreference = 'Stop'",
		"$schemeName = "+psq(s.Name),
		"$folder = "+psq(s.Folder),
		"$roles = @(",
		s.roleTable(),
		")",
		"",
		`$key = 'HKCU:\Control Panel\Cursors'`,
		"$target = Join-Path $env:LOCALAPPDATA (Join-Path 'Cursors' $folder)",
		`$prefix = $target.TrimEnd('\') + '\'`,
		"$props = Get-ItemProperty -Path $key",
		"$current = $props.'(default)'",
		"# In use if the scheme is current, or any live role value points into our folder",
		"# (the user may have saved it under another name).",
		"$inUse = ($current -eq $schemeName)",
		"foreach ($r in $roles) {",
		"    $v = $props.($r[0])",
		"    if ($v) {",
		"        $expanded = [Environment]::ExpandEnvironmentVariables([string]$v)",
		"        if ($expanded.StartsWith($prefix, [StringComparison]::OrdinalIgnoreCase)) { $inUse = $true }",
		"    }",
		"}",
		"if ($inUse) {",
		"    # Windows Default (Aero): take the 17 paths from the system 'Windows Aero' scheme.",
		"    $fallback = @(",
		`        '%SystemRoot%\cursors\aero_arrow.cur', '%SystemRoot%\cursors\aero_helpsel.cur',`,
		`        '%SystemRoot%\cursors\aero_working.ani', '%SystemRoot%\cursors\aero_busy.ani', '', '',`,
		`        '%SystemRoot%\cursors\aero_pen.cur', '%SystemRoot%\cursors\aero_unavail.cur',`,
		`        '%SystemRoot%\cursors\aero_ns.cur', '%SystemRoot%\cursors\aero_ew.cur',`,
		`        '%SystemRoot%\cursors\aero_nwse.cur', '%SystemRoot%\cursors\aero_nesw.cur',`,
		`        '%SystemRoot%\cursors\aero_move.cur', '%SystemRoot%\cursors\aero_up.cur',`,
		`        '%SystemRoot%\cursors\aero_link.cur', '%SystemRoot%\cursors\aero_pin.cur',`,
		`        '%SystemRoot%\cursors\aero_person.cur'`,
		"    )",
		"    $defaults = $fallback",
		"    $aero = $null",
		"    try {",
		`        $aero = (Get-ItemProperty -Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Control Panel\Cursors\Schemes' -ErrorAction Stop).'Windows Aero'`,
		"    } catch { }",
		"    if ($aero) {",
		"        $fields = ([string]$aero).Split(',')",
		"        if ($fields.Count -ge 17) { $defaults = $fields[0..16] }",
		"    }",
		"    for ($i = 0; $i -lt $roles.Count; $i++) {",
		"        New-ItemProperty -Path $key -Name $roles[$i][0] -Value ([string]$defaults[$i]) -PropertyType ExpandString -Force | Out-Null",
		"    }",
		"    Set-ItemProperty -Path $key -Name '(default)' -Value '@main.cpl,-1020'",
		"    New-ItemProperty -Path $key -Name 'Scheme Source' -Value 2 -PropertyType DWord -Force | Out-Null",
		"    Write-Host 'Restored the Windows default cursor scheme'",
		"    "+strings.ReplaceAll(psNative, "\n", "\n    "),
		"    # SPI_SETCURSORS = 0x57; SPIF_UPDATEINIFILE | SPIF_SENDCHANGE = 3",
		"    [void][CursorKit.Native]::SystemParametersInfo(0x57, 0, [IntPtr]::Zero, 3)",
		"} else {",
		"    Write-Host 'Active cursors do not use this scheme; leaving them alone'",
		"}",
		"",
		`$schemes = $key + '\Schemes'`,
		"if (Get-ItemProperty -Path $schemes -Name $schemeName -ErrorAction SilentlyContinue) {",
		"    Remove-ItemProperty -Path $schemes -Name $schemeName",
		"    Write-Host ('Removed scheme ' + $schemeName)",
		"} else {",
		"    Write-Host 'Scheme entry was not registered'",
		"}",
		"",
		"if (Test-Path -LiteralPath $target) {",
		"    Remove-Item -LiteralPath $target -Recurse -Force",
		"    Write-Host ('Removed ' + $target)",
		"} else {",
		"    Write-Host 'Cursor folder was not present'",
		"}",
		"Write-Host 'Done.'",
	)
}

// cmdSafe reports whether s can go into a batch file's echo lines and quoted
// paths without escaping.
func cmdSafe(s string) bool {
	return s != "" && isASCII(s) && !strings.ContainsAny(s, `"%^&|<>!()\/:*?`)
}

// psExe is Windows PowerShell, which every Windows 10 and 11 PC has.
const psExe = `"%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe"`

// InstallCmdFile and UninstallCmdFile name the double-click installers.
// Explorer hides extensions, so the names say what the files do and do not
// look like install.inf and install.ps1.
func (s Scheme) InstallCmdFile() string   { return "Install " + s.Name + ".cmd" }
func (s Scheme) UninstallCmdFile() string { return "Uninstall " + s.Name + ".cmd" }

// runScript returns the batch lines that run a PowerShell script next to the
// batch file. Windows opens a .ps1 file as text on a double-click and, by
// default, refuses to run scripts at all; a batch file runs, and it can
// start PowerShell with the policy bypassed for that one script. The window
// waits for a key at the end, so the user can read whether it worked.
// It jumps to the caller's :notextracted label when the script or a needed
// file is missing, as when the batch file is opened from inside the zip.
// Any exit code but 0 is a failure: "if errorlevel 1" alone misses the
// negative codes of a crashed or interrupted PowerShell.
func runScript(script string, need, done, failed []string) string {
	l := []string{"setlocal EnableExtensions DisableDelayedExpansion"}
	for _, f := range append([]string{script}, need...) {
		l = append(l, `if not exist "%~dp0`+f+`" goto notextracted`)
	}
	l = append(l,
		psExe+` -NoProfile -ExecutionPolicy Bypass -File "%~dp0`+script+`"`,
		"if errorlevel 1 goto failed",
		"if not errorlevel 0 goto failed",
		"echo.",
	)
	l = append(l, done...)
	l = append(l, "echo.", "pause", "exit /b 0", "", ":failed", "echo.")
	l = append(l, failed...)
	l = append(l, "echo.", "pause", "exit /b 1", "")
	return lines(l...)
}

// InstallCmd returns a batch file that runs InstallPS1 on a double-click:
// no admin rights, and the cursors change at once. Put it next to
// install.ps1 and the cursor files.
func (s Scheme) InstallCmd() (string, error) {
	arrow := s.Files["Arrow"]
	for _, v := range []string{s.Name, arrow} {
		if !cmdSafe(v) {
			return "", fmt.Errorf("%q: batch files need plain ASCII without quotes, slashes or shell symbols", v)
		}
	}
	return lines(
		"@echo off",
		"rem Installs "+s.Name+" for the current user: no admin rights needed, and",
		"rem the cursors change at once. It runs install.ps1, which Windows does",
		"rem not run on a double-click.",
	) + runScript("install.ps1",
		[]string{arrow},
		[]string{
			"echo " + s.Name + " is installed and in use.",
			"echo To go back, double-click Uninstall " + s.Name + ".",
		},
		[]string{
			"echo " + s.Name + " was not installed. The message above says why.",
			"echo If this PC blocks scripts, install.inf may work instead, with admin",
			"echo rights: see How to install. On a work PC, ask whoever manages it.",
		},
	) + lines(
		":notextracted",
		"echo This has to run from the extracted folder, next to the cursor files.",
		"echo Right-click the zip file, choose Extract All, then open the extracted",
		"echo folder and double-click Install "+s.Name+" again.",
		"echo.",
		"pause",
		"exit /b 1",
	), nil
}

// UninstallCmd returns a batch file that runs UninstallPS1 on a
// double-click. Put it next to uninstall.ps1.
func (s Scheme) UninstallCmd() (string, error) {
	if !cmdSafe(s.Name) {
		return "", fmt.Errorf("%q: batch files need plain ASCII without quotes, slashes or shell symbols", s.Name)
	}
	return lines(
		"@echo off",
		"rem Removes "+s.Name+" for the current user. If it is in use, it puts back",
		"rem the Windows default cursors first. It runs uninstall.ps1, which Windows",
		"rem does not run on a double-click.",
	) + runScript("uninstall.ps1",
		nil,
		[]string{"echo " + s.Name + " is removed."},
		[]string{"echo " + s.Name + " was not removed. The message above says why."},
	) + lines(
		":notextracted",
		"echo This has to run from the extracted folder, next to uninstall.ps1.",
		"echo Right-click the zip file, choose Extract All, then open the extracted",
		"echo folder and double-click Uninstall "+s.Name+" again.",
		"echo.",
		"pause",
		"exit /b 1",
	), nil
}

// HowToFile names the plain-text instructions that ship with the scheme.
const HowToFile = "How to install.txt"

// HowTo returns the plain-text instructions for the scheme folder: the
// double-click installer first, then the other ways. footer lines, such as
// the license and the project's address, go at the end.
func (s Scheme) HowTo(footer ...string) string {
	in := strings.TrimSuffix(s.InstallCmdFile(), ".cmd")
	un := strings.TrimSuffix(s.UninstallCmdFile(), ".cmd")
	l := []string{
		s.Name + " cursors for Windows 10 and 11",
		"",
		"To install",
		"",
		"1. Extract the zip first: right-click it and choose Extract All.",
		`2. In the extracted folder, double-click "` + in + `".`,
		"   If Windows asks whether to run it, choose Run (or More info, then",
		"   Run anyway). It needs no admin rights, and your cursors change at",
		"   once.",
		"",
		"To remove",
		"",
		`Double-click "` + un + `". If ` + s.Name + " is in use, it puts back",
		"the Windows default cursors first.",
		"",
		"Other ways to install",
		"",
		"- install.inf: right-click it and choose Install (on Windows 11, under",
		"  Show more options), then allow the admin prompt. It copies the cursors",
		`  to C:\Windows\Cursors\` + s.Folder + " and adds " + s.Name + " to the list of",
		"  schemes. Then press Windows+R, type main.cpl, press Enter, open the",
		"  Pointers tab, pick " + s.Name + ", and press OK. To remove it, double-click",
		`  "` + un + `": it puts back the default cursors and takes`,
		"  " + s.Name + ` off the list. The files in C:\Windows\Cursors\` + s.Folder,
		"  stay until you delete that folder, which needs admin rights.",
		"- install.ps1: for PowerShell users. From this folder, run",
		`  powershell -ExecutionPolicy Bypass -File .\install.ps1`,
		"  and remove it the same way with uninstall.ps1.",
		"",
		"Some cursors belong to apps, not to Windows: the open hand for dragging,",
		"the arrow that selects a line in Word, and tool cursors such as zoom.",
		"No cursor scheme can change them.",
	}
	if len(footer) > 0 {
		l = append(append(l, ""), footer...)
	}
	return lines(l...)
}
