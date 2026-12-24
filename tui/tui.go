package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/tinkthemaker/sigil/locket"
	"github.com/tinkthemaker/sigil/report"
	"github.com/tinkthemaker/sigil/scan"
)

// Screen represents the current TUI screen. Exactly four, per spec.
type Screen int

const (
	ScanScreen Screen = iota
	ReviewScreen
	RemediateScreen
	SummaryScreen
)

type itemStatus int

const (
	statusPending itemStatus = iota
	statusRemediated
	statusIgnored
)

// item is a finding plus its review state.
type item struct {
	finding  scan.Finding
	status   itemStatus
	storedAs string
}

// Messages.
type scanDoneMsg struct {
	findings []scan.Finding
	err      error
	dur      time.Duration
}

type spinMsg time.Time

type toastClearMsg struct{ id int }

type remediateDoneMsg struct {
	idx    int
	name   string
	err    error
	manual string
}

var spinFrames = []string{"|", "/", "-", "\\"}

// Model is the TUI state.
type Model struct {
	screen  Screen
	version string
	width   int
	height  int

	// scan
	pathInput textinput.Model
	scanning  bool
	scanned   bool
	frame     int
	scanErr   string
	scanDur   time.Duration

	// review
	items   []item
	cursor  int
	offset  int
	details bool

	// remediate
	target    int
	nameInput textinput.Model
	manual    string
	remErr    string
	remBusy   bool

	locket  *locket.Client
	toast   string
	toastID int
}

// Init starts the first scan immediately so the spinner is honest.
func (m Model) Init() tea.Cmd {
	return tea.Batch(runScan(m.pathInput.Value()), spinTick())
}

func runScan(path string) tea.Cmd {
	return func() tea.Msg {
		start := time.Now()
		findings, err := scan.NewScanner().Scan(path)
		return scanDoneMsg{findings: findings, err: err, dur: time.Since(start)}
	}
}

func spinTick() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(t time.Time) tea.Msg { return spinMsg(t) })
}

func runRemediate(c *locket.Client, idx int, name, value string) tea.Cmd {
	return func() tea.Msg {
		if !c.IsAvailable() {
			return remediateDoneMsg{idx: idx, name: name, manual: c.ManualCommand(name, value)}
		}
		if err := c.Add(name, value); err != nil {
			return remediateDoneMsg{idx: idx, name: name, err: err, manual: c.ManualCommand(name, value)}
		}
		return remediateDoneMsg{idx: idx, name: name}
	}
}

func (m *Model) setToast(s string) tea.Cmd {
	m.toast = s
	m.toastID++
	id := m.toastID
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg { return toastClearMsg{id} })
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case spinMsg:
		if m.scanning || m.remBusy {
			m.frame++
			return m, spinTick()
		}
		return m, nil

	case scanDoneMsg:
		m.scanning = false
		m.scanned = true
		m.scanDur = msg.dur
		m.cursor, m.offset = 0, 0
		if msg.err != nil {
			m.scanErr = msg.err.Error()
			return m, nil
		}
		m.scanErr = ""
		m.items = make([]item, len(msg.findings))
		for i, f := range msg.findings {
			m.items[i] = item{finding: f}
		}
		m.screen = ReviewScreen
		return m, m.setToast(fmt.Sprintf("scan complete · %d finding(s) in %s", len(m.items), msg.dur.Round(time.Millisecond)))

	case remediateDoneMsg:
		m.remBusy = false
		if msg.err != nil {
			m.remErr = msg.err.Error()
			m.manual = msg.manual
			return m, nil
		}
		if msg.manual != "" {
			m.remErr = "locket not found in PATH"
			m.manual = msg.manual
			return m, nil
		}
		m.items[msg.idx].status = statusRemediated
		m.items[msg.idx].storedAs = msg.name
		m.screen = ReviewScreen
		return m, m.setToast(replacementHint(m.items[msg.idx].finding, msg.name))

	case toastClearMsg:
		if msg.id == m.toastID {
			m.toast = ""
		}
		return m, nil

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	switch m.screen {
	case ScanScreen:
		return m.handleScanKey(msg)
	case ReviewScreen:
		return m.handleReviewKey(msg)
	case RemediateScreen:
		return m.handleRemediateKey(msg)
	case SummaryScreen:
		return m.handleSummaryKey(msg)
	}
	return m, nil
}

func (m Model) handleScanKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.scanning {
		return m, nil
	}
	switch msg.String() {
	case "enter":
		path := strings.TrimSpace(m.pathInput.Value())
		if path == "" {
			path = "."
			m.pathInput.SetValue(path)
		}
		m.scanning = true
		m.scanErr = ""
		return m, tea.Batch(runScan(path), spinTick())
	case "tab":
		if m.scanned {
			m.screen = ReviewScreen
		}
		return m, nil
	case "esc":
		return m, tea.Quit
	}
	// Delegate all other keypresses (typing, cursor movement, paste,
	// word deletion) to the textinput component.
	var cmd tea.Cmd
	m.pathInput, cmd = m.pathInput.Update(msg)
	return m, cmd
}

func (m Model) handleReviewKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.items)-1 {
			m.cursor++
		}
	case "g":
		m.cursor = 0
	case "G":
		if len(m.items) > 0 {
			m.cursor = len(m.items) - 1
		}
	case "d":
		m.details = !m.details
	case "i":
		if m.cursor < len(m.items) {
			it := &m.items[m.cursor]
			if it.status == statusIgnored {
				it.status = statusPending
				return m, m.setToast("finding restored")
			}
			if it.status == statusPending {
				it.status = statusIgnored
				return m, m.setToast("finding ignored")
			}
		}
	case "r", "enter":
		if m.cursor < len(m.items) && m.items[m.cursor].status == statusPending {
			m.target = m.cursor
			m.nameInput.SetValue(suggestName(m.items[m.cursor].finding))
			m.manual, m.remErr = "", ""
			m.screen = RemediateScreen
		}
	case "1", "esc":
		m.screen = ScanScreen
	case "4", "tab":
		m.screen = SummaryScreen
	}
	m.clampScroll()
	return m, nil
}

func (m Model) handleRemediateKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.remBusy {
		return m, nil
	}
	// manual-command mode: locket missing or errored
	if m.manual != "" {
		switch msg.String() {
		case "esc":
			m.screen = ReviewScreen
		case "m":
			m.items[m.target].status = statusRemediated
			m.items[m.target].storedAs = m.nameInput.Value()
			m.screen = ReviewScreen
			return m, m.setToast("marked as handled · run the command above")
		}
		return m, nil
	}
	switch msg.String() {
	case "esc":
		m.screen = ReviewScreen
		return m, nil
	case "enter":
		name := strings.TrimSpace(m.nameInput.Value())
		if name == "" {
			return m, nil
		}
		m.remBusy = true
		m.remErr = ""
		return m, tea.Batch(
			runRemediate(m.locket, m.target, name, m.items[m.target].finding.Match),
			spinTick(),
		)
	}
	// Delegate typing to textinput
	var cmd tea.Cmd
	m.nameInput, cmd = m.nameInput.Update(msg)
	return m, cmd
}

func (m Model) handleSummaryKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "esc", "2", "tab":
		m.screen = ReviewScreen
	case "1":
		m.screen = ScanScreen
	case "j":
		if err := report.WriteJSON("sigil-report.json", m.findings(), m.pathInput.Value()); err != nil {
			return m, m.setToast("export failed: " + err.Error())
		}
		return m, m.setToast("◆ wrote sigil-report.json")
	case "m":
		if err := report.WriteMarkdown("sigil-report.md", m.findings(), m.pathInput.Value()); err != nil {
			return m, m.setToast("export failed: " + err.Error())
		}
		return m, m.setToast("◆ wrote sigil-report.md")
	}
	return m, nil
}

func (m *Model) clampScroll() {
	visible := m.listHeight()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+visible {
		m.offset = m.cursor - visible + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m Model) listHeight() int {
	h := m.height - 8
	if m.details {
		h -= 8
	}
	if h < 3 {
		h = 3
	}
	return h
}

func (m Model) findings() []scan.Finding {
	out := make([]scan.Finding, len(m.items))
	for i, it := range m.items {
		out[i] = it.finding
	}
	return out
}

// counts returns totals by review status.
func (m Model) counts() (pending, remediated, ignored int) {
	for _, it := range m.items {
		switch it.status {
		case statusPending:
			pending++
		case statusRemediated:
			remediated++
		case statusIgnored:
			ignored++
		}
	}
	return
}

func (m Model) severityCounts() map[scan.Severity]int {
	c := map[scan.Severity]int{}
	for _, it := range m.items {
		c[it.finding.Severity]++
	}
	return c
}

// suggestName derives an UPPER_SNAKE locket name from the finding,
// e.g. config.py + "OpenAI API Key" → CONFIG_OPENAI_API_KEY.
func suggestName(f scan.Finding) string {
	base := filepath.Base(f.File)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if stem == "" { // dotfiles like .env
		stem = strings.TrimPrefix(base, ".")
	}
	raw := strings.ToUpper(stem + "_" + f.Pattern)
	var b strings.Builder
	lastUnderscore := true
	for _, r := range raw {
		switch {
		case r >= 'A' && r <= 'Z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastUnderscore = false
		default:
			if !lastUnderscore {
				b.WriteRune('_')
				lastUnderscore = true
			}
		}
	}
	return strings.Trim(b.String(), "_")
}

// Run launches the TUI on the scan screen and starts scanning path.
func Run(path, version string) error {
	pi := textinput.New()
	pi.SetValue(path)
	pi.Prompt = "path → "
	pi.CharLimit = 256
	pi.Focus()

	ni := textinput.New()
	ni.Prompt = ""
	ni.CharLimit = 128

	m := Model{
		screen:    ScanScreen,
		version:   version,
		pathInput: pi,
		nameInput: ni,
		scanning:  true,
		locket:    locket.NewClient(),
		width:     80,
		height:    24,
	}
	_, err := tea.NewProgram(m).Run()
	return err
}
