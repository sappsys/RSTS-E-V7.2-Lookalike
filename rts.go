package rsts

import (
	"fmt"
	"strings"
	"unicode"
)

func (s *Shell) jobRTS() string {
	if s != nil && strings.EqualFold(s.rts, "RSX") {
		return "RSX"
	}
	return "BASIC"
}

func (s *Shell) cmdSwitch(rest string) error {
	name := strings.ToUpper(strings.TrimSpace(rest))
	if i := strings.IndexByte(name, '/'); i >= 0 {
		name = strings.TrimSpace(name[:i])
	}
	if name == "" {
		fmt.Fprintf(s.out, "RTS is %s\n", s.jobRTS())
		return nil
	}
	switch {
	case name == "BASIC" || strings.HasPrefix("BASIC", name) || name == "BASIC+" || name == "BAC":
		s.rts = "BASIC"
		s.syncJob()
		return nil
	case name == "RSX" || strings.HasPrefix("RSX", name):
		if _, err := s.needLogin(); err != nil {
			return err
		}
		s.rts = "RSX"
		s.syncJob()
		return nil
	case name == "RT11" || strings.HasPrefix("RT11", name) || name == "RT11M":
		return fsErr("Can't find RTS")
	default:
		return fsErr("Can't find RTS")
	}
}

const helpRSX = `RSX MCR. Commands at > :

  SWITCH [BASIC|RSX]    run-time system (SWITCH BASIC returns to Ready)
  RUN filespec          run a .TSK (or $PIP, $DIR, $SYSTAT …)
  MCR command [args]    run an MCR command directly
  PIP [args]            file operations (copy, delete, rename, list)
  DIR [filespec]        directory listing
  COPY src dst          copy a file
  SYSTAT [/switches]    system status
  WHO                   logged-in users
  MOUNT dev: pack       mount a disk pack
  DISMOUNT dev:         dismount a disk pack
  BYE                   log off
  HELLO                 log in as another user
  HELP [command]        this list

RUN $NAME runs the system task NAME as a CUSP (PIP, DIR, SYSTAT, etc.).
MCR NAME runs the same way. BASIC-PLUS programs need SWITCH BASIC.
`

const helpRSXRun = `RUN filespec

Under RSX the default extension is .TSK. Use RUN $NAME for system
tasks: RUN $PIP, RUN $DIR, RUN $SYSTAT, RUN $SORT, RUN $RUNOFF.
BASIC-PLUS .BAS / .BAC and Pascal are Wrong RTS; SWITCH BASIC first.

This system does not execute MACRO-11 binaries. A file named .TSK
that is not a known system task is ?Not a task.
`

const helpRSXBye = `HELLO [ppn]         log in (password prompt)
BYE                 log off
EXIT / QUIT         same as BYE here; at Bye they stop the emulator
                    on the console
`

func (s *Shell) cmdHelpRSX(rest string) {
	topic := strings.ToUpper(strings.TrimSpace(rest))
	if i := strings.IndexByte(topic, '/'); i >= 0 {
		topic = topic[:i]
	}
	name := matchRSXHelp(topic)
	if name == "" {
		t := strings.TrimSpace(rest)
		if t == "" {
			t = "that"
		}
		fmt.Fprintf(s.out, "?No help on %s\n", t)
		fmt.Fprintln(s.out, "Type HELP for a list of commands.")
		return
	}
	switch name {
	case "HELP":
		fmt.Fprintln(s.out, strings.TrimRight(helpRSX, "\n"))
	case "SWITCH":
		fmt.Fprintln(s.out, strings.TrimRight(helpText["SWITCH"], "\n"))
	case "RUN":
		fmt.Fprintln(s.out, strings.TrimRight(helpRSXRun, "\n"))
	case "PIP":
		fmt.Fprintln(s.out, strings.TrimRight(helpText["FILES"], "\n"))
	case "SYSTAT":
		fmt.Fprintln(s.out, strings.TrimRight(helpText["SYSTAT"], "\n"))
	case "BYE":
		fmt.Fprintln(s.out, strings.TrimRight(helpRSXBye, "\n"))
	}
}

func matchRSXHelp(topic string) string {
	if topic == "" {
		return "HELP"
	}
	opts := []struct{ name, canon string }{
		{"HELP", "HELP"}, {"HLP", "HELP"},
		{"SWITCH", "SWITCH"}, {"RSX", "SWITCH"}, {"RTS", "SWITCH"},
		{"RUN", "RUN"}, {"MCR", "RUN"},
		{"PIP", "PIP"}, {"DIR", "PIP"}, {"COPY", "PIP"},
		{"SYSTAT", "SYSTAT"}, {"SYS", "SYSTAT"}, {"WHO", "SYSTAT"},
		{"BYE", "BYE"}, {"LOGOUT", "BYE"}, {"EXIT", "BYE"}, {"QUIT", "BYE"},
		{"HELLO", "BYE"}, {"LOGIN", "BYE"},
	}
	for _, o := range opts {
		if o.name == topic {
			return o.canon
		}
	}
	canon := ""
	for _, o := range opts {
		if !strings.HasPrefix(o.name, topic) {
			continue
		}
		if canon == "" {
			canon = o.canon
		} else if canon != o.canon {
			return ""
		}
	}
	return canon
}

// rsxCUSPs maps MCR/RUN $xxx names to library CUSP names.
var rsxCUSPs = map[string]string{
	"PIP": "PIP", "DIR": "DIRECT", "DIRECT": "DIRECT", "CAT": "DIRECT",
	"SYSTAT": "SYSTAT", "SYS": "SYSTAT", "WHO": "SYSTAT",
	"QUE": "QUE", "QUEUE": "QUE", "QUMRUN": "QUMRUN",
	"SORT": "SORT", "RUNOFF": "RUNOFF", "RNO": "RUNOFF",
	"BACKUP": "BACKUP", "BCK": "BACKUP",
	"SUBMIT": "SUBMIT", "BATCH": "SUBMIT",
	"PLEASE": "PLEASE", "OPR": "PLEASE",
	"QUOLST": "QUOLST", "QUOTA": "QUOLST",
	"CCL": "CCL",
	"TTYSET": "TTYSET",
	"UTILITY": "UTILITY",
}

// dispatchMCR runs an MCR verb+args: maps to a library CUSP when known,
// otherwise reports the error RSX would give for a missing task.
func (s *Shell) dispatchMCR(verb, rest string) {
	v := strings.ToUpper(verb)
	if cusp, ok := rsxCUSPs[v]; ok {
		if err := s.runLibraryCUSP(cusp, rest); err != nil {
			fmt.Fprintf(s.out, "?%s\n", strings.TrimPrefix(err.Error(), "?"))
		}
		return
	}
	fmt.Fprintf(s.out, "?Invalid command -- %s\n", verb)
}

func (s *Shell) rsxTurn() error {
	fmt.Fprint(s.out, ">")
	line, err := s.readLine("")
	if err != nil {
		return err
	}
	line = strings.TrimRight(line, "\n")
	if strings.TrimSpace(line) == "" {
		return nil
	}
	stripped := strings.TrimLeft(line, " \t")
	if stripped != "" && unicode.IsDigit(rune(stripped[0])) {
		fmt.Fprintln(s.out, "?Wrong RTS")
		return nil
	}
	verb, rest := splitVerb(stripped)
	switch verb {
	case "SWITCH":
		return s.cmdSwitch(rest)
	case "RUN":
		// RUN $NAME → system CUSP; RUN filespec → RSX task lookup
		name := strings.TrimSpace(rest)
		if strings.HasPrefix(name, "$") {
			taskVerb, taskRest := splitVerb(strings.TrimPrefix(name, "$"))
			s.dispatchMCR(taskVerb, taskRest)
		} else {
			s.runRSX(rest)
		}
		return nil
	case "MCR":
		// MCR verb [args] — direct MCR command
		mverb, mrest := splitVerb(strings.TrimSpace(rest))
		s.dispatchMCR(mverb, mrest)
		return nil
	case "BYE", "LOGOUT", "EXIT", "QUIT":
		s.cmdBye(rest)
		return nil
	case "HELP", "HLP":
		s.cmdHelpRSX(rest)
		return nil
	case "HELLO", "LOGIN":
		s.cmdHello(rest)
		return nil
	default:
		// Also accept bare CUSP names at the MCR prompt directly.
		if _, ok := rsxCUSPs[verb]; ok {
			s.dispatchMCR(verb, rest)
			return nil
		}
		fmt.Fprintln(s.out, "?Invalid command")
		return nil
	}
}

func (s *Shell) runRSX(rest string) {
	name := strings.TrimSpace(rest)
	if name == "" {
		fmt.Fprintln(s.out, "?Can't find file or account")
		return
	}
	spec, err := s.parseSpec(name, "TSK")
	if err != nil {
		fmt.Fprintf(s.out, "?%s\n", strings.TrimPrefix(err.Error(), "?"))
		return
	}
	if spec.ExtGiven && spec.Ext != "TSK" {
		fmt.Fprintln(s.out, "?Wrong RTS")
		return
	}
	spec.Ext = "TSK"
	acct, err := s.needLogin()
	if err != nil {
		fmt.Fprintf(s.out, "?%s\n", strings.TrimPrefix(err.Error(), "?"))
		return
	}
	if s.Disk.Exists(spec, acct.Proj, acct.Prog, s.priv()) {
		fmt.Fprintln(s.out, "?Not a task")
		return
	}
	fmt.Fprintln(s.out, "?Can't find file or account")
}
