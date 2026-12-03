package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/filepicker"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gopkg.in/yaml.v3"
)

type screen int

const (
	screenMenu screen = iota
	screenFilePicker
	screenTextInput
	screenResults
	screenCustomRules
)

type validationMode int

const (
	modeSyntaxOnly validationMode = iota
	modeWorkflow
	modeActionlint
)

type model struct {
	screen         screen
	width          int
	height         int
	cursor         int
	menuItems      []string
	mode           validationMode
	filePicker     filepicker.Model
	selectedFile   string
	textInput      textinput.Model
	textArea       textarea.Model
	results        []string
	err            error
	customRules    []customRule
	ruleInput      textinput.Model
	ruleArea       textarea.Model
	editingRule    int
	showHelp       bool
}

type customRule struct {
	Name        string
	Description string
	Pattern     string
	compiled    *regexp.Regexp
}

type validationResult struct {
	path   string
	errors []string
	ok     bool
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D56F4")).
			MarginLeft(2)

	itemStyle = lipgloss.NewStyle().
			PaddingLeft(4)

	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color("#7D56F4")).
				Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF5555"))

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#50FA7B"))

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8BE9FD"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4")).
			Italic(true)
)

func initialModel() model {
	fp := filepicker.New()
	fp.AllowedTypes = []string{".yml", ".yaml", ".yaml", ".yml"}
	fp.CurrentDirectory, _ = os.Getwd()

	ti := textinput.New()
	ti.Placeholder = "Enter file path..."
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 50

	ta := textarea.New()
	ta.Placeholder = "Paste YAML content here..."
	ta.SetWidth(60)
	ta.SetHeight(15)
	ta.Focus()

	ri := textinput.New()
	ri.Placeholder = "Rule name..."
	ri.Focus()
	ri.CharLimit = 64
	ri.Width = 40

	ra := textarea.New()
	ra.Placeholder = "Enter regex pattern..."
	ra.SetWidth(50)
	ra.SetHeight(3)
	ra.Focus()

	return model{
		screen:    screenMenu,
		menuItems: []string{"Validate File(s)", "Validate from Text", "Custom Rules", "Quit"},
		mode:      modeWorkflow,
		filePicker: fp,
		textInput:  ti,
		textArea:   ta,
		ruleInput:  ri,
		ruleArea:   ra,
		customRules: []customRule{
			{
				Name:        "No hardcoded secrets",
				Description: "Detects potential secrets in workflow files",
				Pattern:     `(?i)(password|secret|token|key)\s*[:=]\s*["']?[^"'\s]+["']?`,
			},
			{
				Name:        "Require timeout",
				Description: "Ensures jobs have timeout-minutes set",
				Pattern:     `timeout-minutes`,
			},
		},
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.textArea.SetWidth(msg.Width - 10)
		m.textArea.SetHeight(msg.Height - 10)
		m.ruleArea.SetWidth(msg.Width - 10)
		return m, nil

	case tea.KeyMsg:
		switch m.screen {
		case screenMenu:
			return m.updateMenu(msg)
		case screenFilePicker:
			return m.updateFilePicker(msg)
		case screenTextInput:
			return m.updateTextInput(msg)
		case screenResults:
			return m.updateResults(msg)
		case screenCustomRules:
			return m.updateCustomRules(msg)
		}
	}

	var cmd tea.Cmd
	switch m.screen {
	case screenFilePicker:
		m.filePicker, cmd = m.filePicker.Update(msg)
		if didSelect, path := m.filePicker.DidSelectFile(msg); didSelect {
			m.selectedFile = path
			m.results = m.validateFile(path)
			m.screen = screenResults
		}
	case screenTextInput:
		m.textInput, cmd = m.textInput.Update(msg)
	case screenCustomRules:
		m.ruleInput, cmd = m.ruleInput.Update(msg)
		m.ruleArea, cmd = m.ruleArea.Update(msg)
	}

	return m, cmd
}

func (m model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.menuItems)-1 {
			m.cursor++
		}
	case "enter", " ":
		switch m.cursor {
		case 0:
			m.screen = screenFilePicker
			return m, m.filePicker.Init()
		case 1:
			m.screen = screenTextInput
			m.textArea.SetValue("")
			m.textArea.Focus()
			return m, nil
		case 2:
			m.screen = screenCustomRules
			m.editingRule = -1
			return m, nil
		case 3:
			return m, tea.Quit
		}
	case "1":
		m.mode = modeSyntaxOnly
	case "2":
		m.mode = modeWorkflow
	case "3":
		m.mode = modeActionlint
	case "?":
		m.showHelp = !m.showHelp
	}
	return m, nil
}

func (m model) updateFilePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc":
		m.screen = screenMenu
		return m, nil
	case "ctrl+a":
		m.mode = (m.mode + 1) % 3
		return m, nil
	}
	var cmd tea.Cmd
	m.filePicker, cmd = m.filePicker.Update(msg)
	if didSelect, path := m.filePicker.DidSelectFile(msg); didSelect {
		m.selectedFile = path
		m.results = m.validateFile(path)
		m.screen = screenResults
	}
	return m, cmd
}

func (m model) updateTextInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenMenu
		return m, nil
	case "ctrl+s":
		m.mode = (m.mode + 1) % 3
		return m, nil
	case "ctrl+v":
		content := m.textArea.Value()
		m.results = m.validateYAML(content, "<pasted>")
		m.screen = screenResults
		return m, nil
	case "ctrl+e":
		path := strings.TrimSpace(m.textInput.Value())
		if path != "" {
			m.results = m.validateFile(path)
			m.screen = screenResults
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.textArea, cmd = m.textArea.Update(msg)
	return m, cmd
}

func (m model) updateResults(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "enter":
		m.screen = screenMenu
		return m, nil
	}
	return m, nil
}

func (m model) updateCustomRules(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc":
		m.screen = screenMenu
		return m, nil
	case "a":
		m.editingRule = len(m.customRules)
		m.customRules = append(m.customRules, customRule{})
		m.ruleInput.SetValue("")
		m.ruleArea.SetValue("")
		m.ruleInput.Focus()
		return m, nil
	case "d":
		if m.cursor >= 0 && m.cursor < len(m.customRules) {
			m.customRules = append(m.customRules[:m.cursor], m.customRules[m.cursor+1:]...)
			if m.cursor >= len(m.customRules) && m.cursor > 0 {
				m.cursor--
			}
		}
		return m, nil
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.customRules)-1 {
			m.cursor++
		}
	case "enter":
		if m.editingRule >= 0 {
			name := strings.TrimSpace(m.ruleInput.Value())
			pattern := strings.TrimSpace(m.ruleArea.Value())
			if name != "" && pattern != "" {
				re, err := regexp.Compile(pattern)
				if err == nil {
					if m.editingRule < len(m.customRules) {
						m.customRules[m.editingRule] = customRule{
							Name:     name,
							Pattern:  pattern,
							compiled: re,
						}
					}
					m.editingRule = -1
				}
			}
		} else if m.cursor >= 0 && m.cursor < len(m.customRules) {
			m.editingRule = m.cursor
			m.ruleInput.SetValue(m.customRules[m.cursor].Name)
			m.ruleArea.SetValue(m.customRules[m.cursor].Pattern)
			m.ruleInput.Focus()
		}
	}

	var cmd tea.Cmd
	if m.editingRule >= 0 {
		if m.ruleInput.Focused() && msg.String() == "tab" {
			m.ruleInput.Blur()
			m.ruleArea.Focus()
		} else {
			m.ruleInput, cmd = m.ruleInput.Update(msg)
			m.ruleArea, cmd = m.ruleArea.Update(msg)
		}
	}
	return m, cmd
}

func (m model) View() string {
	switch m.screen {
	case screenMenu:
		return m.viewMenu()
	case screenFilePicker:
		return m.viewFilePicker()
	case screenTextInput:
		return m.viewTextInput()
	case screenResults:
		return m.viewResults()
	case screenCustomRules:
		return m.viewCustomRules()
	}
	return "Unknown screen"
}

func (m model) viewMenu() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("🔧 GitHub YAML Validator") + "\n\n")

	for i, item := range m.menuItems {
		if i == m.cursor {
			b.WriteString(selectedItemStyle.Render("> " + item) + "\n")
		} else {
			b.WriteString(itemStyle.Render("  " + item) + "\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(infoStyle.Render("Validation Mode: " + m.modeString()) + "\n")
	b.WriteString(helpStyle.Render("Press 1/2/3 to change mode, ? for help") + "\n")

	if m.showHelp {
		b.WriteString("\n")
		b.WriteString(helpStyle.Render("Modes:\n"))
		b.WriteString(helpStyle.Render("  1 = Syntax only (basic YAML parsing)\n"))
		b.WriteString(helpStyle.Render("  2 = Workflow checks (GitHub Actions schema)\n"))
		b.WriteString(helpStyle.Render("  3 = Actionlint (requires actionlint binary)\n"))
		b.WriteString("\n")
		b.WriteString(helpStyle.Render("Navigation: ↑/↓ or j/k to move, Enter to select, q to quit\n"))
	}

	return b.String()
}

func (m model) viewFilePicker() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("📁 Select YAML File") + "\n\n")
	b.WriteString(m.filePicker.View() + "\n")
	b.WriteString(helpStyle.Render("Mode: "+m.modeString()+" | Ctrl+A to cycle | Esc to go back") + "\n")
	return b.String()
}

func (m model) viewTextInput() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("📝 Paste YAML Content") + "\n\n")
	b.WriteString(m.textArea.View() + "\n")
	b.WriteString(helpStyle.Render("Ctrl+V = validate | Ctrl+S = cycle mode | Esc = back") + "\n")
	return b.String()
}

func (m model) viewResults() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("📋 Validation Results") + "\n\n")

	if len(m.results) == 0 {
		b.WriteString(successStyle.Render("✅ All checks passed!"))
	} else {
		for _, result := range m.results {
			if strings.HasPrefix(result, "✅") {
				b.WriteString(successStyle.Render(result) + "\n")
			} else if strings.HasPrefix(result, "❌") {
				b.WriteString(errorStyle.Render(result) + "\n")
			} else {
				b.WriteString(result + "\n")
			}
		}
	}

	b.WriteString("\n" + helpStyle.Render("Press Enter or Esc to return to menu") + "\n")
	return b.String()
}

func (m model) viewCustomRules() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("⚙️  Custom Validation Rules") + "\n\n")

	if m.editingRule >= 0 {
		b.WriteString(infoStyle.Render("Editing Rule") + "\n")
		b.WriteString("Name:\n")
		b.WriteString(m.ruleInput.View() + "\n\n")
		b.WriteString("Regex Pattern:\n")
		b.WriteString(m.ruleArea.View() + "\n")
		b.WriteString(helpStyle.Render("Enter = save | Tab = switch field | Esc = cancel") + "\n")
	} else {
		if len(m.customRules) == 0 {
			b.WriteString(helpStyle.Render("No custom rules defined. Press 'a' to add one.\n"))
		} else {
			for i, rule := range m.customRules {
				if i == m.cursor {
					b.WriteString(selectedItemStyle.Render("> "+rule.Name) + "\n")
				} else {
					b.WriteString(itemStyle.Render("  "+rule.Name) + "\n")
				}
				b.WriteString(helpStyle.Render("    Pattern: " + rule.Pattern) + "\n")
			}
		}
		b.WriteString("\n" + helpStyle.Render("a = add | d = delete | Enter = edit | Esc = back") + "\n")
	}

	return b.String()
}

func (m model) modeString() string {
	switch m.mode {
	case modeSyntaxOnly:
		return "Syntax Only"
	case modeWorkflow:
		return "Workflow Checks"
	case modeActionlint:
		return "Actionlint"
	}
	return "Unknown"
}

func (m model) validateFile(path string) []string {
	content, err := os.ReadFile(path)
	if err != nil {
		return []string{fmt.Sprintf("❌ Error reading file: %v", err)}
	}
	return m.validateYAML(string(content), path)
}

func (m model) validateYAML(content, source string) []string {
	var results []string

	// Basic YAML syntax check
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(content), &doc); err != nil {
		results = append(results, fmt.Sprintf("❌ YAML syntax error: %v", err))
		return results
	}

	if m.mode == modeSyntaxOnly {
		results = append(results, fmt.Sprintf("✅ %s: YAML syntax OK", source))
		return results
	}

	// Workflow structure checks
	if errs := m.checkWorkflowStructure(&doc); len(errs) > 0 {
		for _, err := range errs {
			results = append(results, fmt.Sprintf("❌ %s: %s", source, err))
		}
	}

	// Custom rules
	for _, rule := range m.customRules {
		if rule.compiled == nil {
			continue
		}
		if rule.compiled.MatchString(content) {
			results = append(results, fmt.Sprintf("❌ %s: Custom rule failed - %s", source, rule.Name))
		}
	}

	// Actionlint
	if m.mode == modeActionlint {
		if actionlintErrs := m.runActionlint(content, source); len(actionlintErrs) > 0 {
			results = append(results, actionlintErrs...)
		}
	}

	if len(results) == 0 {
		results = append(results, fmt.Sprintf("✅ %s: All checks passed", source))
	}

	return results
}

func (m model) checkWorkflowStructure(doc *yaml.Node) []string {
	var errors []string

	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return []string{"expected a workflow mapping at the top level"}
	}

	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return []string{"expected a workflow mapping at the top level"}
	}

	var hasOn, hasJobs bool
	for i := 0; i < len(root.Content); i += 2 {
		key := root.Content[i].Value
		switch key {
		case "on":
			hasOn = true
			if !m.isValidEvents(root.Content[i+1]) {
				errors = append(errors, "on: expected an event name, list of events, or event mapping")
			}
		case "jobs":
			hasJobs = true
			if errs := m.checkJobs(root.Content[i+1]); len(errs) > 0 {
				errors = append(errors, errs...)
			}
		}
	}

	if !hasOn {
		errors = append(errors, "missing required field 'on'")
	}
	if !hasJobs {
		errors = append(errors, "missing required field 'jobs'")
	}

	return errors
}

func (m model) isValidEvents(node *yaml.Node) bool {
	switch node.Kind {
	case yaml.ScalarNode:
		return node.Value != ""
	case yaml.SequenceNode:
		return len(node.Content) > 0
	case yaml.MappingNode:
		return len(node.Content) > 0
	}
	return false
}

func (m model) checkJobs(node *yaml.Node) []string {
	var errors []string

	if node.Kind != yaml.MappingNode {
		return []string{"jobs: expected a nonempty mapping of job IDs to jobs"}
	}

	jobIDPattern := regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

	for i := 0; i < len(node.Content); i += 2 {
		jobID := node.Content[i].Value
		if !jobIDPattern.MatchString(jobID) {
			errors = append(errors, fmt.Sprintf(
				"jobs: invalid job ID %q; use letters, digits, '_' or '-', starting with a letter or '_'",
				jobID))
			continue
		}

		job := node.Content[i+1]
		if job.Kind != yaml.MappingNode {
			errors = append(errors, fmt.Sprintf("jobs.%s: expected a mapping", jobID))
			continue
		}

		if errs := m.checkJob(jobID, job); len(errs) > 0 {
			errors = append(errors, errs...)
		}
	}

	return errors
}

func (m model) checkJob(jobID string, job *yaml.Node) []string {
	var errors []string
	location := fmt.Sprintf("jobs.%s", jobID)

	var hasUses, hasRunsOn, hasSteps bool
	for i := 0; i < len(job.Content); i += 2 {
		key := job.Content[i].Value
		switch key {
		case "uses":
			hasUses = true
			if job.Content[i+1].Value == "" {
				errors = append(errors, fmt.Sprintf("%s.uses: expected a reusable workflow reference", location))
			}
		case "runs-on":
			hasRunsOn = true
		case "steps":
			hasSteps = true
			if errs := m.checkSteps(jobID, job.Content[i+1]); len(errs) > 0 {
				errors = append(errors, errs...)
			}
		}
	}

	if hasUses {
		if hasRunsOn || hasSteps {
			errors = append(errors, fmt.Sprintf("%s: a reusable workflow job cannot set 'runs-on' or 'steps'", location))
		}
	} else {
		if !hasRunsOn {
			errors = append(errors, fmt.Sprintf("%s: missing required field 'runs-on'", location))
		}
		if !hasSteps {
			errors = append(errors, fmt.Sprintf("%s: missing required field 'steps'", location))
		}
	}

	return errors
}

func (m model) checkSteps(jobID string, steps *yaml.Node) []string {
	var errors []string
	location := fmt.Sprintf("jobs.%s.steps", jobID)

	if steps.Kind != yaml.SequenceNode || len(steps.Content) == 0 {
		return []string{fmt.Sprintf("%s: expected a nonempty list of steps", location)}
	}

	for idx, step := range steps.Content {
		if step.Kind != yaml.MappingNode {
			errors = append(errors, fmt.Sprintf("%s (step %d): expected a mapping", location, idx+1))
			continue
		}

		var hasRun, hasUses bool
		for i := 0; i < len(step.Content); i += 2 {
			key := step.Content[i].Value
			if key == "run" {
				hasRun = true
			} else if key == "uses" {
				hasUses = true
			}
		}

		if (hasRun && hasUses) || (!hasRun && !hasUses) {
			errors = append(errors, fmt.Sprintf(
				"%s (step %d): expected exactly one of 'run' or 'uses'",
				location, idx+1))
		}
	}

	return errors
}

func (m model) runActionlint(content, source string) []string {
	actionlintPath, err := exec.LookPath("actionlint")
	if err != nil {
		return []string{fmt.Sprintf("❌ %s: actionlint not found on PATH", source)}
	}

	tmpFile, err := os.CreateTemp("", "*.yml")
	if err != nil {
		return []string{fmt.Sprintf("❌ %s: failed to create temp file: %v", source, err)}
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		return []string{fmt.Sprintf("❌ %s: failed to write temp file: %v", source, err)}
	}
	tmpFile.Close()

	cmd := exec.Command(actionlintPath, "-no-color", "-shellcheck=", "-pyflakes=", tmpFile.Name())
	output, err := cmd.CombinedOutput()

	var results []string
	if len(output) > 0 {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if line != "" {
				results = append(results, fmt.Sprintf("❌ %s: %s", filepath.Base(source), line))
			}
		}
	}

	if err != nil && cmd.ProcessState.ExitCode() != 1 {
		results = append(results, fmt.Sprintf("❌ %s: actionlint failed with code %d", source, cmd.ProcessState.ExitCode()))
	}

	return results
}
