package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/user/tcgplayer-tui/internal/api"
	"github.com/user/tcgplayer-tui/internal/cache"
)

type Screen int

const (
	ScreenAuth Screen = iota
	ScreenMainMenu
	ScreenCatalogMenu
	ScreenPricingMenu
	ScreenSettingsMenu
	ScreenInput
	ScreenResponse
)

type Model struct {
	screen        Screen
	menuStack     []Menu
	indexStack    []int
	currentMenu   Menu
	selectedIndex int
	client        *api.Client
	catalogAPI    *api.CatalogAPI
	pricingAPI    *api.PricingAPI
	authenticated bool
	err           error
	loading       bool

	// Input screen
	inputs        []textinput.Model
	focusedInput  int
	currentAction *MenuAction

	// Response screen
	viewport       viewport.Model
	responseData   string
	responseStatus string
	responseTime   time.Duration
	ready          bool

	// Auth screen
	authInputs  []textinput.Model
	authFocused int

	width  int
	height int
}

type apiResponseMsg struct {
	data []byte
	err  error
	time time.Duration
}

type Menu struct {
	Title  string
	Items  []MenuItem
	Screen Screen // Indicates which screen this menu corresponds to (helps restoring state).
}

type MenuItem struct {
	Label  string
	Action MenuAction
}

type MenuAction struct {
	Type   ActionType
	Target interface{} // Can be Menu, APICall, or other actions
}

type ActionType int

const (
	ActionSubmenu ActionType = iota
	ActionAPICall
	ActionSettings
	ActionQuit
)

type APICall struct {
	Name        string
	Description string
	Params      []Param
	Execute     func(*Model, map[string]string) ([]byte, error)
}

type Param struct {
	Name        string
	Label       string
	Placeholder string
	Default     string
	Required    bool
	Help        string
}

// NewModel creates a new application model
func NewModel() Model {
	client := api.NewClient()

	m := Model{
		client:        client,
		catalogAPI:    api.NewCatalogAPI(client),
		pricingAPI:    api.NewPricingAPI(client),
		authenticated: false,
		menuStack:     []Menu{},
		indexStack:    []int{},
		selectedIndex: 0,
		loading:       false,
	}

	// Check if we have a valid cached token
	if cache.IsTokenValid() {
		m.screen = ScreenMainMenu
		m.authenticated = true
		m.currentMenu = getMainMenu()
		_ = client.LoadCachedToken()
	} else {
		// Try to authenticate with env vars
		pubKey := os.Getenv("TCGPLAYER_PUBLIC_KEY")
		privKey := os.Getenv("TCGPLAYER_PRIVATE_KEY")

		if pubKey != "" && privKey != "" {
			err := client.Authenticate(pubKey, privKey)
			if err == nil {
				m.screen = ScreenMainMenu
				m.authenticated = true
				m.currentMenu = getMainMenu()
			} else {
				// Auth failed, show auth screen
				m.screen = ScreenAuth
				m.initAuthInputs()
				m.err = fmt.Errorf("auto-authentication failed: %w", err)
			}
		} else {
			m.screen = ScreenAuth
			m.initAuthInputs()
		}
	}

	return m
}

func (m *Model) initAuthInputs() {
	m.authInputs = make([]textinput.Model, 2)

	// Public Key input
	m.authInputs[0] = textinput.New()
	m.authInputs[0].Placeholder = "Public Key (Client ID)"
	m.authInputs[0].Focus()
	m.authInputs[0].Width = 50
	m.authInputs[0].Prompt = ""

	if pubKey := os.Getenv("TCGPLAYER_PUBLIC_KEY"); pubKey != "" {
		m.authInputs[0].SetValue(pubKey)
	}

	// Private Key input
	m.authInputs[1] = textinput.New()
	m.authInputs[1].Placeholder = "Private Key (Client Secret)"
	m.authInputs[1].EchoMode = textinput.EchoPassword
	m.authInputs[1].Width = 50
	m.authInputs[1].Prompt = ""

	if privKey := os.Getenv("TCGPLAYER_PRIVATE_KEY"); privKey != "" {
		m.authInputs[1].SetValue(privKey)
	}

	m.authFocused = 0
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Initialize or update viewport when switching to response screen
		if m.screen == ScreenResponse {
			if !m.ready {
				m.viewport = viewport.New(msg.Width, msg.Height-8)
				m.viewport.SetContent(m.responseData)
				m.ready = true
			} else {
				m.viewport.Width = msg.Width
				m.viewport.Height = msg.Height - 8
			}
		}

		return m, nil

	case apiResponseMsg:
		m.loading = false
		m.responseTime = msg.time

		if msg.err != nil {
			m.responseData = fmt.Sprintf("Error: %s", msg.err.Error())
			m.responseStatus = "Error"
		} else {
			var prettyJSON bytes.Buffer
			if err := json.Indent(&prettyJSON, msg.data, "", "  "); err != nil {
				m.responseData = string(msg.data)
			} else {
				m.responseData = prettyJSON.String()
			}
			m.responseStatus = "Success"
		}

		if m.width > 0 && m.height > 0 {
			m.viewport = viewport.New(m.width, m.height-8)
			m.viewport.SetContent(m.responseData)
			m.ready = true
		}

		return m, nil

	case tea.KeyMsg:
		switch m.screen {
		case ScreenAuth:
			return m.updateAuth(msg)
		case ScreenMainMenu, ScreenCatalogMenu, ScreenPricingMenu, ScreenSettingsMenu:
			return m.updateMenu(msg)
		case ScreenInput:
			return m.updateInput(msg)
		case ScreenResponse:
			return m.updateResponse(msg)
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.width == 0 {
		return "Initializing..."
	}

	if m.loading {
		return m.viewLoading()
	}

	switch m.screen {
	case ScreenAuth:
		return m.viewAuth()
	case ScreenMainMenu, ScreenCatalogMenu, ScreenPricingMenu, ScreenSettingsMenu:
		return m.viewMenu()
	case ScreenInput:
		return m.viewInput()
	case ScreenResponse:
		return m.viewResponse()
	}

	return "Unknown screen"
}

func (m Model) viewLoading() string {
	var b strings.Builder
	b.WriteString("\n\n")
	b.WriteString(TitleStyle.Render("⏳ Loading..."))
	b.WriteString("\n\n")
	b.WriteString(HelpStyle.Render("Making API request, please wait..."))
	return lipgloss.NewStyle().Padding(2).Render(b.String())
}

func (m Model) viewAuth() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("TCGplayer API Authentication"))
	b.WriteString("\n\n")

	if m.err != nil {
		b.WriteString(ErrorStyle.Render("Error: " + m.err.Error()))
		b.WriteString("\n\n")
	}

	b.WriteString(InputLabelStyle.Render("Public Key:"))
	b.WriteString("\n")
	b.WriteString(m.authInputs[0].View())
	b.WriteString("\n\n")

	b.WriteString(InputLabelStyle.Render("Private Key:"))
	b.WriteString("\n")
	b.WriteString(m.authInputs[1].View())
	b.WriteString("\n\n")

	help := "↑/↓: navigate • enter: authenticate • ctrl+c: quit"
	b.WriteString(HelpStyle.Render(help))

	return lipgloss.NewStyle().Padding(2).Render(b.String())
}

func (m *Model) updateAuth(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc":
		return m, tea.Quit
	case "up", "shift+tab":
		m.authFocused--
		if m.authFocused < 0 {
			m.authFocused = len(m.authInputs) - 1
		}
		for i := range m.authInputs {
			if i == m.authFocused {
				m.authInputs[i].Focus()
			} else {
				m.authInputs[i].Blur()
			}
		}
	case "down", "tab":
		m.authFocused++
		if m.authFocused >= len(m.authInputs) {
			m.authFocused = 0
		}
		for i := range m.authInputs {
			if i == m.authFocused {
				m.authInputs[i].Focus()
			} else {
				m.authInputs[i].Blur()
			}
		}
	case "enter":
		pubKey := m.authInputs[0].Value()
		privKey := m.authInputs[1].Value()

		if pubKey == "" || privKey == "" {
			m.err = fmt.Errorf("both keys are required")
			return m, nil
		}

		err := m.client.Authenticate(pubKey, privKey)
		if err != nil {
			m.err = err
			return m, nil
		}

		m.authenticated = true
		m.screen = ScreenMainMenu
		m.currentMenu = getMainMenu()
		m.err = nil
		return m, nil
	}

	var cmd tea.Cmd
	m.authInputs[m.authFocused], cmd = m.authInputs[m.authFocused].Update(msg)
	return m, cmd
}

func (m Model) viewMenu() string {
	var b strings.Builder

	// Breadcrumb
	breadcrumb := []string{"TCGplayer API"}
	for _, menu := range m.menuStack {
		breadcrumb = append(breadcrumb, menu.Title)
	}
	b.WriteString(StatusBarStyle.Render(strings.Join(breadcrumb, " > ")))
	b.WriteString("\n\n")

	// Title
	b.WriteString(TitleStyle.Render(m.currentMenu.Title))
	b.WriteString("\n")

	// Menu items
	for i, item := range m.currentMenu.Items {
		if i == m.selectedIndex {
			b.WriteString(SelectedMenuItemStyle.Render("▶ " + item.Label))
		} else {
			b.WriteString(MenuItemStyle.Render("  " + item.Label))
		}
		b.WriteString("\n")
	}

	// Help
	b.WriteString("\n")
	help := "↑/↓: navigate • enter: select • esc/h: back • q: quit"
	if len(m.menuStack) == 0 {
		help = "↑/↓: navigate • enter: select • q: quit"
	}
	b.WriteString(HelpStyle.Render(help))

	return lipgloss.NewStyle().Padding(2).Render(b.String())
}

func (m *Model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q":
		return m, tea.Quit
	case "up", "k":
		m.selectedIndex--
		if m.selectedIndex < 0 {
			m.selectedIndex = len(m.currentMenu.Items) - 1
		}
	case "down", "j":
		m.selectedIndex++
		if m.selectedIndex >= len(m.currentMenu.Items) {
			m.selectedIndex = 0
		}
	case "esc", "h":
		m.restorePreviousMenu()
	case "enter", "l", "right":
		if m.selectedIndex < len(m.currentMenu.Items) {
			item := m.currentMenu.Items[m.selectedIndex]
			return m.handleMenuAction(item.Action)
		}
	}

	return m, nil
}

func (m *Model) handleMenuAction(action MenuAction) (tea.Model, tea.Cmd) {
	switch action.Type {
	case ActionSubmenu:
		submenu := action.Target.(Menu)
		m.menuStack = append(m.menuStack, m.currentMenu)
		m.indexStack = append(m.indexStack, m.selectedIndex)
		m.currentMenu = submenu
		m.selectedIndex = 0
		return m, nil

	case ActionAPICall:
		apiCall := action.Target.(APICall)
		m.currentAction = &action

		// Push current menu and index so we can return here after the API flow
		m.menuStack = append(m.menuStack, m.currentMenu)
		m.indexStack = append(m.indexStack, m.selectedIndex)

		// Initialize inputs for this API call
		m.inputs = make([]textinput.Model, len(apiCall.Params))
		for i, param := range apiCall.Params {
			input := textinput.New()
			input.Placeholder = param.Placeholder
			input.Width = 50
			input.Prompt = ""
			if param.Default != "" {
				input.SetValue(param.Default)
			}
			if i == 0 {
				input.Focus()
			}
			m.inputs[i] = input
		}
		m.focusedInput = 0
		m.screen = ScreenInput
		return m, nil

	case ActionSettings:
		if sa, ok := action.Target.(SettingsAction); ok {
			switch sa {
			case SettingsViewToken:
				return m.viewTokenStatus()
			case SettingsRefreshToken:
				return m.refreshToken()
			case SettingsClearToken:
				return m.clearToken()
			}
		}

	case ActionQuit:
		return m, tea.Quit
	}

	return m, nil
}

func (m *Model) viewTokenStatus() (tea.Model, tea.Cmd) {
	tokenCache, err := cache.LoadToken()
	var status string
	if err != nil {
		status = "No token cached"
	} else {
		expiresIn := time.Until(tokenCache.ExpiresAt)
		status = fmt.Sprintf("Token expires in: %s", expiresIn.Round(time.Second))
	}
	return m.showResponse(status, "Token Status"), nil
}

func (m *Model) refreshToken() (tea.Model, tea.Cmd) {
	err := m.client.EnsureAuthenticated()
	if err != nil {
		m.err = err
		return m, nil
	}
	return m.showResponse("Token refreshed successfully", "Success"), nil
}

func (m *Model) clearToken() (tea.Model, tea.Cmd) {
	_ = cache.ClearToken()
	return m.showResponse("Token cache cleared", "Success"), nil
}

func (m *Model) showResponse(data, status string) tea.Model {
	m.menuStack = append(m.menuStack, m.currentMenu)
	m.indexStack = append(m.indexStack, m.selectedIndex)

	m.responseData = data
	m.responseStatus = status
	m.screen = ScreenResponse
	m.ready = false
	m.loading = false

	if m.width > 0 && m.height > 0 {
		m.viewport = viewport.New(m.width, m.height-8)
		m.viewport.SetContent(m.responseData)
		m.ready = true
	}

	return m
}

func (m *Model) restorePreviousMenu() {
	if len(m.menuStack) > 0 {
		last := m.menuStack[len(m.menuStack)-1]
		m.menuStack = m.menuStack[:len(m.menuStack)-1]
		m.currentMenu = last
	} else {
		m.currentMenu = getMainMenu()
	}

	if len(m.indexStack) > 0 {
		m.selectedIndex = m.indexStack[len(m.indexStack)-1]
		m.indexStack = m.indexStack[:len(m.indexStack)-1]
	} else {
		m.selectedIndex = 0
	}

	// Use the menu's Screen when available; this avoids brittle title-based mapping.
	if m.currentMenu.Screen != 0 {
		m.screen = m.currentMenu.Screen
	} else {
		m.screen = ScreenMainMenu
	}
}

func (m Model) viewInput() string {
	if m.currentAction == nil {
		return "No action"
	}

	apiCall := m.currentAction.Target.(APICall)
	var b strings.Builder

	b.WriteString(TitleStyle.Render(apiCall.Name))
	b.WriteString("\n")
	if apiCall.Description != "" {
		b.WriteString(InputHelpStyle.Render(apiCall.Description))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	for i, param := range apiCall.Params {
		label := param.Label
		if param.Required {
			label += " *"
		}
		b.WriteString(InputLabelStyle.Render(label + ":"))
		b.WriteString("\n")
		b.WriteString(m.inputs[i].View())
		if param.Help != "" {
			b.WriteString("\n")
			b.WriteString(InputHelpStyle.Render(param.Help))
		}
		b.WriteString("\n\n")
	}

	if m.err != nil {
		b.WriteString(ErrorStyle.Render("Error: " + m.err.Error()))
		b.WriteString("\n\n")
	}

	help := "↑/↓: navigate • enter: submit • esc: cancel"
	b.WriteString(HelpStyle.Render(help))

	return lipgloss.NewStyle().Padding(2).Render(b.String())
}

func (m *Model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.err = nil
		m.restorePreviousMenu()
		return m, nil
	case "up", "shift+tab":
		m.focusedInput--
		if m.focusedInput < 0 {
			m.focusedInput = len(m.inputs) - 1
		}
		for i := range m.inputs {
			if i == m.focusedInput {
				m.inputs[i].Focus()
			} else {
				m.inputs[i].Blur()
			}
		}
	case "down", "tab":
		m.focusedInput++
		if m.focusedInput >= len(m.inputs) {
			m.focusedInput = 0
		}
		for i := range m.inputs {
			if i == m.focusedInput {
				m.inputs[i].Focus()
			} else {
				m.inputs[i].Blur()
			}
		}
	case "enter":
		return m.executeAPICall()
	}

	var cmd tea.Cmd
	m.inputs[m.focusedInput], cmd = m.inputs[m.focusedInput].Update(msg)
	return m, cmd
}

func (m *Model) executeAPICall() (tea.Model, tea.Cmd) {
	if m.currentAction == nil {
		return m, nil
	}

	apiCall := m.currentAction.Target.(APICall)

	params := make(map[string]string)
	for i, param := range apiCall.Params {
		value := m.inputs[i].Value()
		if param.Required && value == "" {
			m.err = fmt.Errorf("required field: %s", param.Label)
			return m, nil
		}
		params[param.Name] = value
	}

	// Switch to response screen with loading state
	m.screen = ScreenResponse
	m.loading = true
	m.ready = false
	m.err = nil

	// Return command that will execute async
	return m, m.makeAPIRequest(apiCall, params)
}

// makeAPIRequest creates a Cmd that executes the API call asynchronously
func (m *Model) makeAPIRequest(apiCall APICall, params map[string]string) tea.Cmd {
	return func() tea.Msg {
		start := time.Now()
		data, err := apiCall.Execute(m, params)
		return apiResponseMsg{
			data: data,
			err:  err,
			time: time.Since(start),
		}
	}
}

func (m Model) viewResponse() string {
	if !m.ready {
		return m.viewLoading()
	}

	var b strings.Builder

	statusText := fmt.Sprintf("Status: %s | Response Time: %s", m.responseStatus, m.responseTime.Round(time.Millisecond))
	b.WriteString(StatusBarStyle.Width(m.width).Render(statusText))
	b.WriteString("\n\n")
	b.WriteString(m.viewport.View())
	b.WriteString("\n\n")
	b.WriteString(HelpStyle.Render("↑/↓/pgup/pgdn: scroll • w: write to file • c: copy to clipboard • r: re-run • esc: back"))

	return b.String()
}

func (m *Model) updateResponse(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc":
		// Go back to previous screen
		m.loading = false
		m.restorePreviousMenu()
		return m, nil
	case "r":
		// Re-run the same request
		if m.currentAction != nil {
			return m.executeAPICall()
		}
	case "w":
		return m.writeResponseToFile()
	case "c":
		return m.copyToClipboard()
	}

	// Handle viewport scrolling
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m *Model) writeResponseToFile() (tea.Model, tea.Cmd) {
	filename := fmt.Sprintf("tcgplayer-response-%s.json", time.Now().Format("20060102-150405"))
	err := os.WriteFile(filename, []byte(m.responseData), 0644)
	if err != nil {
		m.err = err
		return m, nil
	}

	// Show success message temporarily
	m.responseStatus = fmt.Sprintf("Saved to %s", filename)
	return m, nil
}

func (m *Model) copyToClipboard() (tea.Model, tea.Cmd) {
	// Prefer a friendly message if the user doesn't have xclip available.
	if _, err := exec.LookPath("xclip"); err != nil {
		m.responseStatus = "xclip not installed"
		return m, nil
	}

	cmd := exec.Command("xclip", "-selection", "clipboard")
	cmd.Stdin = strings.NewReader(m.responseData)
	if err := cmd.Run(); err != nil {
		m.responseStatus = "Failed to copy (xclip error)"
		return m, nil
	}

	m.responseStatus = "Copied to clipboard"
	return m, nil
}
