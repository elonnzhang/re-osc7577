package osc7577

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	frameLimit = 2048
	argLimit   = 64
)

// ErrFrameTooLarge indicates that a report exceeds the terminal frame limit.
var ErrFrameTooLarge = errors.New("OSC report exceeds 2048 bytes")

// ReportHeader holds the fields shared by all reports. Need optionally lists
// the names of fields the terminal must understand to accept the report.
type ReportHeader struct {
	PID  int
	Time time.Time
	Need []string
}

// ArmReport registers a relaunch command. Argv includes the executable name
// or absolute path, followed by its arguments. An empty Cwd omits the field.
type ArmReport struct {
	Header ReportHeader
	Argv   []string
	Cwd    string
}

// ClearReport removes the registration for the owning process in Header.
// The clear=1 field is implied by this report type.
type ClearReport struct {
	Header ReportHeader
}

// Encode serializes and signs an arm report. The token itself is not transmitted.
func (r ArmReport) Encode(token string) (string, error) {
	if err := ValidateFields(r.Argv, r.Cwd); err != nil {
		return "", err
	}
	body, err := r.Header.prefix()
	if err != nil {
		return "", err
	}
	encodedArgs := make([]string, len(r.Argv))
	for i, arg := range r.Argv {
		encodedArgs[i] = base64.StdEncoding.EncodeToString([]byte(arg))
	}
	body += ":argv=" + strings.Join(encodedArgs, ",")
	if r.Cwd != "" {
		body += ":cwd=" + base64.StdEncoding.EncodeToString([]byte(r.Cwd))
	}
	return r.Header.encode(body, token)
}

// Encode serializes and signs a clear report. The token itself is not transmitted.
func (r ClearReport) Encode(token string) (string, error) {
	body, err := r.Header.prefix()
	if err != nil {
		return "", err
	}
	return r.Header.encode(body+":clear=1", token)
}

// ValidateFields checks the relaunch command and optional cwd before encoding.
func ValidateFields(argv []string, cwd string) error {
	if len(argv) == 0 || len(argv) > argLimit || argv[0] == "" ||
		(!filepath.IsAbs(argv[0]) && (strings.HasPrefix(argv[0], "-") || strings.ContainsRune(argv[0], '/'))) ||
		(cwd != "" && !filepath.IsAbs(cwd)) {
		return errors.New("invalid recovery arguments or working directory")
	}
	for _, value := range argv {
		if !validText(value) {
			return errors.New("OSC recovery field contains invalid text")
		}
	}
	if !validText(cwd) {
		return errors.New("OSC recovery field contains invalid text")
	}
	return nil
}

func validText(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, unicode.IsControl)
}

func (h ReportHeader) prefix() (string, error) {
	if h.PID <= 0 || h.Time.Unix() <= 0 {
		return "", errors.New("OSC report requires a positive pid and Unix timestamp")
	}
	return "pid=" + strconv.Itoa(h.PID) + ":time=" + strconv.FormatInt(h.Time.Unix(), 10), nil
}

func (h ReportHeader) encode(body, token string) (string, error) {
	for _, key := range h.Need {
		if key == "" || strings.ContainsFunc(key, func(c rune) bool { return c < 'a' || c > 'z' }) {
			return "", fmt.Errorf("invalid OSC required field name %q", key)
		}
	}
	if len(h.Need) > 0 {
		body += ":need=" + strings.Join(h.Need, ",")
	}
	mac := sha256.Sum256([]byte(body + ":" + token))
	frame := fmt.Sprintf("\x1b]7577;%s:mac=%x\x1b\\", body, mac)
	if len(frame) > frameLimit {
		return "", ErrFrameTooLarge
	}
	return frame, nil
}
