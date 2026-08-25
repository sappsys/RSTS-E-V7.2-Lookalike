package rsts

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestConfigSerialList(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{`serial = "/dev/ttyUSB0"`, []string{"/dev/ttyUSB0"}},
		{`serial = "/dev/ttyUSB0,/dev/ttyS0"`, []string{"/dev/ttyUSB0", "/dev/ttyS0"}},
		{`serial = "/dev/ttyUSB0, /dev/ttyS0 , /dev/ttyS1"`,
			[]string{"/dev/ttyUSB0", "/dev/ttyS0", "/dev/ttyS1"}},
		{`serial = ""`, nil},
		{`serial = " , "`, nil},
		{`serial = "/dev/ttyS0"  # one line`, []string{"/dev/ttyS0"}},
	}
	for _, c := range cases {
		cfg := DefaultConfig()
		if err := parseTOML(c.in, &cfg); err != nil {
			t.Errorf("%s: %v", c.in, err)
			continue
		}
		cfg.clamp()
		if !reflect.DeepEqual(cfg.Serial, c.want) {
			t.Errorf("%s gave %#v, want %#v", c.in, cfg.Serial, c.want)
		}
	}
}

func TestConfigSerialDefaultsToNone(t *testing.T) {
	cfg := DefaultConfig()
	if len(cfg.Serial) != 0 {
		t.Fatalf("default config has serial lines: %#v", cfg.Serial)
	}
	// The file written on first run must parse back to the same thing.
	if err := parseTOML(defaultConfigTOML, &cfg); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Serial) != 0 {
		t.Fatalf("the default config.toml turns on serial lines: %#v", cfg.Serial)
	}
	if !strings.Contains(defaultConfigTOML, "serial") {
		t.Fatal("the default config.toml should mention serial")
	}
	for _, key := range []string{
		"max_users", "telnet_port", "telnet_bind", "telnet", "console",
		"serial", "disk", "guest", "login", "limit_iterations",
	} {
		if !strings.Contains(defaultConfigTOML, key+" =") {
			t.Fatalf("the default config.toml should list %s", key)
		}
	}
}

func TestLimitIterationsConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.LimitIterations {
		t.Fatal("limit_iterations defaults on")
	}
	if err := parseTOML("limit_iterations = true", &cfg); err != nil {
		t.Fatal(err)
	}
	if !cfg.LimitIterations {
		t.Fatal("limit_iterations = true was ignored")
	}
	sys, err := NewSystem(t.TempDir(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer waitJobs(sys, 0)
	defer sys.Close()
	job, err := sys.Attach("T")
	if err != nil {
		t.Fatal(err)
	}
	sh := sys.newSession(job, &bytes.Buffer{}, &quietTerm{})
	if !sh.Basic.limitIterations {
		t.Fatal("limit_iterations did not apply to the job")
	}
	off := DefaultConfig()
	sys2, err := NewSystem(t.TempDir(), off)
	if err != nil {
		t.Fatal(err)
	}
	defer waitJobs(sys2, 0)
	defer sys2.Close()
	job2, err := sys2.Attach("T")
	if err != nil {
		t.Fatal(err)
	}
	sh2 := sys2.newSession(job2, &bytes.Buffer{}, &quietTerm{})
	if sh2.Basic.limitIterations {
		t.Fatal("a default job should not cap iterations")
	}
}
