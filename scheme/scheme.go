// Package scheme describes a Windows mouse-cursor scheme (the cursor roles of
// Mouse Properties) and generates the installers for it: a classic INF,
// PowerShell scripts that install it for the current user, double-click batch
// files that run those scripts, and a how-to.
package scheme

import (
	"fmt"
	"strings"
)

// Role is one cursor role. Reg is the value name under HKCU\Control Panel\Cursors
// and Label is what Mouse Properties calls it.
type Role struct{ Reg, Label string }

// Roles lists the 15 roles a scheme draws, in the order of the scheme string
// stored under HKCU\Control Panel\Cursors\Schemes.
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
}

// WindowsRoles end the scheme string, after Roles. Windows 11 showed its own
// Location Select and Person Select whatever a scheme named for them: after
// SPI_SETCURSORS, at sign-in, and after picking the scheme in Mouse
// Properties. So a scheme draws neither, and the installers leave both empty.
var WindowsRoles = []Role{
	{"Pin", "Location Select"},
	{"Person", "Person Select"},
}

// Scheme is a named set of cursor files.
type Scheme struct {
	Name   string            // scheme name shown in Mouse Properties
	Folder string            // folder name under the install root
	Files  map[string]string // Role.Reg -> file name, for each of Roles
	// Retired names files that earlier versions installed and this one does
	// not. The PowerShell scripts delete them along with the scheme's own.
	Retired []string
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
	// The scheme list is comma-separated, so no path in it can hold a comma.
	if strings.Contains(s.Folder, ",") {
		return "", fmt.Errorf("folder %q: the Windows scheme list cannot hold a path with a comma", s.Folder)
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
	for range WindowsRoles {
		paths = append(paths, "")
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

// psTables declares the tables both scripts use: $roles, from roleTable;
// $windowsRoles, @(registry name, label) for each of WindowsRoles; and
// $retired, the file names in Retired. $roles and $windowsRoles need two
// entries or more: PowerShell flattens a list of one list into its strings.
func (s Scheme) psTables() string {
	var w []string
	for _, r := range WindowsRoles {
		w = append(w, fmt.Sprintf("    @(%s, %s)", psq(r.Reg), psq(r.Label)))
	}
	var old []string
	for _, f := range s.Retired {
		old = append(old, psq(f))
	}
	return strings.TrimSuffix(lines(
		"$roles = @(",
		s.roleTable(),
		")",
		"# Windows 11 showed its own Location Select and Person Select whatever a",
		"# scheme named for them, so the scheme leaves them empty.",
		"$windowsRoles = @(",
		strings.Join(w, ","+crlf),
		")",
		"# Files that earlier versions installed and this one does not.",
		"$retired = @("+strings.Join(old, ", ")+")",
	), crlf)
}

// psNative declares SystemParametersInfo once per PowerShell session.
const psNative = `if (-not ('CursorKit.Native' -as [type])) {
    Add-Type -Namespace CursorKit -Name Native -MemberDefinition '[DllImport("user32.dll", SetLastError = true)] public static extern bool SystemParametersInfo(uint uiAction, uint uiParam, IntPtr pvParam, uint fWinIni);'
}`

// psIsAdmin is true in an elevated PowerShell. An administrator's ordinary,
// unelevated session counts as not elevated.
const psIsAdmin = `([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)`

// psElevate returns the lines that run this script again, elevated, with the
// given switch, and wait for it. Windows asks the user first; a No throws.
// The elevated run has no window to show an error in, so it writes any error
// to $log, a new file in the user's temp folder, for this run to print.
// $self and $log are paths, which cannot hold a double quote.
func psElevate(indent, sw string) string {
	return indent + `$log = Join-Path ([IO.Path]::GetTempPath()) ('cursor-setup-' + [guid]::NewGuid().ToString() + '.txt')` + crlf +
		indent + `Start-Process -FilePath (Join-Path $env:SystemRoot 'System32\WindowsPowerShell\v1.0\powershell.exe') -ArgumentList ('-NoProfile -ExecutionPolicy Bypass -File "' + $self + '" -` + sw + ` -Log "' + $log + '"') -Verb RunAs -WindowStyle Hidden -Wait`
}

// psElevatedRun returns the block that the elevated run executes: the file
// work alone, any error written to the log, and then it exits. The registry
// is left to the first, unelevated run, since the administrator who allowed
// the elevation may be another account.
func psElevatedRun(sw, work string) string {
	return strings.TrimSuffix(lines(
		"if ($"+sw+") {",
		"    # The elevated run does the file work and stops. The registry below must be the",
		"    # signed-in user's, and the administrator who allowed this may be another account.",
		"    try {",
		"        "+work,
		"    } catch {",
		"        if ($Log) { Set-Content -LiteralPath $Log -Value ([string]$_) }",
		"        exit 1",
		"    }",
		"    exit 0",
		"}",
	), crlf)
}

// indent puts prefix before every line of s but the first, which the caller
// starts.
func indent(s, prefix string) string { return strings.ReplaceAll(s, "\n", "\n"+prefix) }

// psReadLog sets $why to what the elevated run wrote to $log, if anything,
// and deletes the log.
const psReadLog = `if ($log -and (Test-Path -LiteralPath $log)) {
    $why = ([string](Get-Content -LiteralPath $log -Raw)).Trim()
    Remove-Item -LiteralPath $log -Force
}`

// psRemoveFiles deletes only the scheme's own files from a folder, and the
// ones earlier versions put there, and the folder if that empties it, so
// nothing else a user put there is lost.
const psRemoveFiles = `# Deletes this scheme's cursor files, and the ones earlier versions installed,
# from a folder, then the folder if that leaves it empty.
function Remove-CursorFiles([string]$dir) {
    if (-not (Test-Path -LiteralPath $dir)) { return }
    $names = @($retired)
    foreach ($r in $roles) { $names += $r[2] }
    foreach ($n in $names) {
        $f = Join-Path $dir $n
        if (Test-Path -LiteralPath $f) { Remove-Item -LiteralPath $f -Force }
    }
    if (-not (Get-ChildItem -LiteralPath $dir -Force)) { Remove-Item -LiteralPath $dir -Force }
}`

// InstallPS1 returns the installer script. Put it in the same folder as the
// cursor files.
//
// The files go to %SystemRoot%\Cursors\<Folder>, where Windows keeps its own
// cursors and install.inf puts them too, and the registry names them through
// %SystemRoot%. Windows loads the cursors at sign-in in winlogon.exe, which
// left version 1.0's %LOCALAPPDATA% paths unexpanded: it looked for that text
// literally, found no file, and Windows showed its own cursors after every
// restart. It resolves %SystemRoot%, as in Windows' own values. A full path
// into the user's AppData was never tested at sign-in; the Windows folder is
// the layout that was.
//
// Copying into the Windows folder needs an administrator, so the script runs
// itself again elevated for the copy alone. The registry is written by the
// first, unelevated run: whoever types an administrator's password, the
// cursors must change for the user who started the installer.
//
// The same copy deletes the Retired files from the Windows folder, and the
// registry leaves WindowsRoles empty, so nothing in the registry of the user
// who runs it points at a file an earlier version installed. Another account
// that still names them loses nothing: Windows 11 showed its own cursors for
// those roles anyway.
func (s Scheme) InstallPS1() string {
	return lines(
		"# Installs the "+s.Name+" cursor scheme for the current user and applies it.",
		`# Copies the cursor files next to this script to %SystemRoot%\Cursors\`+s.Folder+",",
		"# which asks for administrator permission, then registers the scheme and",
		"# applies it. Safe to run repeatedly.",
		"param([switch]$CopyOnly, [string]$Log)",
		"$ErrorActionPreference = 'Stop'",
		"$schemeName = "+psq(s.Name),
		"$folder = "+psq(s.Folder),
		s.psTables(),
		"",
		"$self = $MyInvocation.MyCommand.Path",
		"$source = $PSScriptRoot",
		"if (-not $source) { $source = Split-Path -Parent $self }",
		"# At sign-in winlogon.exe left LOCALAPPDATA unexpanded and found no file, so",
		"# Windows showed its own cursors. The values below use %SystemRoot%, which it",
		"# resolves.",
		"$target = Join-Path $env:SystemRoot (Join-Path 'Cursors' $folder)",
		"",
		"function Copy-Cursors {",
		"    New-Item -ItemType Directory -Force -Path $target | Out-Null",
		"    foreach ($r in $roles) {",
		"        Copy-Item -LiteralPath (Join-Path $source $r[2]) -Destination (Join-Path $target $r[2]) -Force",
		"    }",
		"    foreach ($n in $retired) {",
		"        $f = Join-Path $target $n",
		"        if (Test-Path -LiteralPath $f) { Remove-Item -LiteralPath $f -Force }",
		"    }",
		"}",
		"",
		"# True when every cursor file in the target folder matches the one next to this",
		"# script, and no file an earlier version installed is left there.",
		"function Test-Copied {",
		"    foreach ($r in $roles) {",
		"        $copy = Join-Path $target $r[2]",
		"        if (-not (Test-Path -LiteralPath $copy)) { return $false }",
		"        if ((Get-FileHash -LiteralPath $copy).Hash -ne (Get-FileHash -LiteralPath (Join-Path $source $r[2])).Hash) { return $false }",
		"    }",
		"    foreach ($n in $retired) {",
		"        if (Test-Path -LiteralPath (Join-Path $target $n)) { return $false }",
		"    }",
		"    return $true",
		"}",
		"",
		psElevatedRun("CopyOnly", "Copy-Cursors"),
		"",
		"foreach ($r in $roles) {",
		"    if (-not (Test-Path -LiteralPath (Join-Path $source $r[2]))) {",
		"        throw ('Missing cursor file next to the script: ' + $r[2])",
		"    }",
		"}",
		"",
		"if (Test-Copied) {",
		"    Write-Host ('The cursor files in ' + $target + ' are up to date')",
		"} else {",
		"    $why = ''",
		"    if ("+psIsAdmin+") {",
		"        Copy-Cursors",
		"    } else {",
		"        Write-Host ('Windows will ask for permission to copy the cursors to ' + $target)",
		"        try {",
		psElevate("            ", "CopyOnly"),
		"        } catch {",
		"            throw ('Windows did not allow copying the cursors to ' + $target + ', so nothing changed. Run the installer again and allow it when Windows asks.')",
		"        }",
		"        "+indent(psReadLog, "        "),
		"    }",
		"    if (-not (Test-Copied)) {",
		"        if (-not $why) { $why = 'Windows gave no reason.' }",
		"        throw ('The cursor files could not be copied to ' + $target + ': ' + $why + ' Your cursor settings were not changed.')",
		"    }",
		"    Write-Host ('Copied ' + $roles.Count + ' cursor files to ' + $target)",
		"}",
		"",
		`$key = 'HKCU:\Control Panel\Cursors'`,
		"# Written through %SystemRoot%, which is the same in every account and process,",
		"# as Windows writes its own schemes.",
		`$regFolder = '%SystemRoot%\Cursors\' + $folder`,
		"$paths = @()",
		"foreach ($r in $roles) {",
		`    $value = $regFolder + '\' + $r[2]`,
		"    New-ItemProperty -Path $key -Name $r[0] -Value $value -PropertyType ExpandString -Force | Out-Null",
		"    $paths += $value",
		"    Write-Host ('  ' + $r[1] + ' (' + $r[0] + ') = ' + $r[2])",
		"}",
		"foreach ($w in $windowsRoles) {",
		"    New-ItemProperty -Path $key -Name $w[0] -Value '' -PropertyType ExpandString -Force | Out-Null",
		"    $paths += ''",
		"    Write-Host ('  ' + $w[1] + ' (' + $w[0] + ') is left to Windows')",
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
		"Write-Host 'Applied.'",
		"",
		psRemoveFiles,
		"# Earlier versions copied the cursors to AppData. Nothing points there now.",
		"if ($env:LOCALAPPDATA) {",
		"    $old = Join-Path $env:LOCALAPPDATA (Join-Path 'Cursors' $folder)",
		"    if (Test-Path -LiteralPath $old) {",
		"        try {",
		"            Remove-CursorFiles $old",
		"            Write-Host ('Removed the copy an earlier version left in ' + $old)",
		"        } catch {",
		"            Write-Host ('Could not remove the copy an earlier version left in ' + $old + ': ' + $_.Exception.Message)",
		"        }",
		"    }",
		"}",
		"Write-Host 'Done.'",
	)
}

// UninstallPS1 returns the matching uninstaller. If the scheme is the current
// one it switches back to Windows' default cursors, all of Roles and
// WindowsRoles; it then removes the scheme entry and the copied files, the
// Retired ones too: from the Windows Cursors folder, which runs the script
// again elevated for the deletion alone, and from the AppData folder that
// earlier versions used.
func (s Scheme) UninstallPS1() string {
	return lines(
		"# Removes the "+s.Name+" cursor scheme for the current user. Safe to run repeatedly.",
		`# Deleting its files from %SystemRoot%\Cursors\`+s.Folder+" asks for administrator permission.",
		"param([switch]$FilesOnly, [string]$Log)",
		"$ErrorActionPreference = 'Stop'",
		"$schemeName = "+psq(s.Name),
		"$folder = "+psq(s.Folder),
		s.psTables(),
		"# All the roles of the scheme string, in its order.",
		"$allRoles = $roles + $windowsRoles",
		"",
		"$self = $MyInvocation.MyCommand.Path",
		"$target = Join-Path $env:SystemRoot (Join-Path 'Cursors' $folder)",
		"# Earlier versions copied the cursors to AppData.",
		"$old = $null",
		"if ($env:LOCALAPPDATA) { $old = Join-Path $env:LOCALAPPDATA (Join-Path 'Cursors' $folder) }",
		"",
		psRemoveFiles,
		"",
		psElevatedRun("FilesOnly", "Remove-CursorFiles $target"),
		"",
		`$key = 'HKCU:\Control Panel\Cursors'`,
		"$props = Get-ItemProperty -Path $key",
		"$current = $props.'(default)'",
		"# In use if the scheme is current, or any live role value points into one of",
		"# our folders (the user may have saved it under another name, or an earlier",
		"# version set Location Select and Person Select too).",
		`$prefixes = @($target.TrimEnd('\') + '\')`,
		`if ($old) { $prefixes += $old.TrimEnd('\') + '\' }`,
		"$inUse = ($current -eq $schemeName)",
		"foreach ($r in $allRoles) {",
		"    $v = $props.($r[0])",
		"    if ($v) {",
		"        $expanded = [Environment]::ExpandEnvironmentVariables([string]$v)",
		"        foreach ($p in $prefixes) {",
		"            if ($expanded.StartsWith($p, [StringComparison]::OrdinalIgnoreCase)) { $inUse = $true }",
		"        }",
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
		"        if ($fields.Count -ge $allRoles.Count) { $defaults = $fields[0..($allRoles.Count - 1)] }",
		"    }",
		"    for ($i = 0; $i -lt $allRoles.Count; $i++) {",
		"        New-ItemProperty -Path $key -Name $allRoles[$i][0] -Value ([string]$defaults[$i]) -PropertyType ExpandString -Force | Out-Null",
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
		"if ($old -and (Test-Path -LiteralPath $old)) {",
		"    Remove-CursorFiles $old",
		"    Write-Host ('Removed the cursor files from ' + $old)",
		"}",
		"",
		"# True while any of this scheme's cursor files, or one an earlier version",
		"# installed, is still in the Windows Cursors folder.",
		"function Test-Present {",
		"    foreach ($r in $roles) {",
		"        if (Test-Path -LiteralPath (Join-Path $target $r[2])) { return $true }",
		"    }",
		"    foreach ($n in $retired) {",
		"        if (Test-Path -LiteralPath (Join-Path $target $n)) { return $true }",
		"    }",
		"    return $false",
		"}",
		"# Every account on this PC shares this folder.",
		"if (Test-Present) {",
		"    $why = ''",
		"    if ("+psIsAdmin+") {",
		"        Remove-CursorFiles $target",
		"    } else {",
		"        Write-Host ('Windows will ask for permission to delete the cursor files from ' + $target)",
		"        try {",
		psElevate("            ", "FilesOnly"),
		"        } catch {",
		"            $why = 'Windows did not allow it.'",
		"        }",
		"        "+indent(psReadLog, "        "),
		"    }",
		"    if (Test-Present) {",
		"        if (-not $why) { $why = 'Windows gave no reason.' }",
		"        throw ($schemeName + ' is no longer in use or in the list of schemes, but its cursor files are still in ' + $target + ': ' + $why + ' Run the uninstaller again and allow it when Windows asks.')",
		"    }",
		"    Write-Host ('Removed the cursor files from ' + $target)",
		"} else {",
		"    Write-Host ('No cursor files to remove from ' + $target)",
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
// one permission prompt for the copy, and the cursors change at once. Put it
// next to install.ps1 and the cursor files.
func (s Scheme) InstallCmd() (string, error) {
	arrow := s.Files["Arrow"]
	for _, v := range []string{s.Name, arrow} {
		if !cmdSafe(v) {
			return "", fmt.Errorf("%q: batch files need plain ASCII without quotes, slashes or shell symbols", v)
		}
	}
	return lines(
		"@echo off",
		"rem Installs "+s.Name+" for the current user, and the cursors change at",
		"rem once. Windows asks for permission to copy them to its Cursors folder.",
		"rem It runs install.ps1, which Windows does not run on a double-click.",
	) + runScript("install.ps1",
		[]string{arrow},
		[]string{
			"echo " + s.Name + " is installed and in use.",
			"echo To go back, double-click Uninstall " + s.Name + ".",
		},
		[]string{
			"echo " + s.Name + " was not installed. The message above says why.",
			"echo If this PC blocks scripts, install.inf may work instead: see How to",
			"echo install. On a work PC, ask whoever manages it.",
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
		"rem the Windows default cursors first. Windows asks for permission to",
		"rem delete the cursor files from its Cursors folder. It runs uninstall.ps1,",
		"rem which Windows does not run on a double-click.",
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
		"   Run anyway).",
		"3. When Windows asks whether to let Windows PowerShell make changes to",
		"   your device, choose Yes, or type an administrator's password if it",
		"   asks for one. That copies the cursors to",
		`   C:\Windows\Cursors\` + s.Folder + ", where Windows finds them again",
		"   after a restart. Your cursors change at once.",
		"",
		"To remove",
		"",
		`Double-click "` + un + `". If ` + s.Name + " is in use, it puts back",
		"the Windows default cursors first. Allow it when Windows asks, as when",
		"installing, so it can delete the cursor files too. Every account on",
		"this PC shares those files: if another account still uses " + s.Name + ",",
		"run the installer again from that account.",
		"",
		"Other ways to install",
		"",
		"- install.inf: right-click it and choose Install (on Windows 11, under",
		"  Show more options), then allow the admin prompt. It copies the cursors",
		`  to C:\Windows\Cursors\` + s.Folder + " and adds " + s.Name + " to the list of",
		"  schemes. Then press Windows+R, type main.cpl, press Enter, open the",
		"  Pointers tab, pick " + s.Name + ", and press OK. To remove it, double-click",
		`  "` + un + `", as above.`,
		"- install.ps1: for PowerShell users. From this folder, run",
		`  powershell -ExecutionPolicy Bypass -File .\install.ps1`,
		"  and remove it the same way with uninstall.ps1.",
		"",
		"Location Select and Person Select keep the Windows look. Windows 11",
		"shows its own for those two whatever a scheme sets, so " + s.Name,
		"has none.",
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
