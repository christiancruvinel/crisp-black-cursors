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
	for _, want := range []string{"%LOCALAPPDATA%", "ExpandString", "Scheme Source", `Control Panel\Cursors`, `\Schemes`} {
		if !strings.Contains(in, want) {
			t.Errorf("install lacks %q", want)
		}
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
