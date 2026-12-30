package components

import (
	"fleetglance/internal/console/engine"

	"charm.land/lipgloss/v2"
)

const (
	ColorDivider       = "#1A2426"
	ColorTextPrimary   = "#E6E6E6"
	ColorTextSecondary = "#B8B8B8"
	ColorTextMuted     = "#8A8F91"
	ColorTextDim       = "#5B6366"
	ColorOnline        = "#29E64A"
	ColorFailed        = "#FF426D"
	ColorContainers    = "#A855F7"
	ColorCPU           = "#29E64A"
	ColorRAM           = "#0084FF"
	ColorDisk          = "#F2C300"
	ColorNeutralIcon   = "#8A8F91"
)

var shipAccentColors = []string{
	"#29E64A",
	"#00D6D6",
	"#0084FF",
	"#A855F7",
	"#F2C300",
	"#FF8A00",
	"#FF426D",
	"#B7F000",
}

type IconSet struct {
	Ships      string
	Containers string
	Ship       string
	Status     string
	CPU        string
	RAM        string
	Disk       string
	Uptime     string
}

var Icons = IconSet{
	Ships:      "",
	Containers: "",
	Ship:       "",
	Status:     "",
	CPU:        "",
	RAM:        "󰘚",
	Disk:       "",
	Uptime:     "",
}

var (
	BackgroundStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorTextPrimary))

	TitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorTextPrimary)).
			Bold(true)

	SummaryStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorTextSecondary))

	ContentStyle = lipgloss.NewStyle()

	TopBarStyle = lipgloss.NewStyle()

	PanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder())

	HeaderStyle = lipgloss.NewStyle().
			Bold(true)

	LabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorTextSecondary))

	ValueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorTextPrimary))

	MutedValueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorTextMuted))

	DimValueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorTextDim))

	DividerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorDivider))

	OnlineStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorOnline))

	FailedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorFailed))

	NeutralIconStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(ColorNeutralIcon))

	RowStyle = lipgloss.NewStyle()
)

func ShipAccentByIndex(index int) string {
	return shipAccentColors[index%len(shipAccentColors)]
}

func renderReachability(status engine.PollStatus) string {
	if status.Health == engine.HealthPending {
		return MutedValueStyle.Render("PENDING")
	}
	if status.Online {
		return OnlineStyle.Render("ONLINE")
	}
	return FailedStyle.Render("OFFLINE")
}

func renderHealth(health engine.Health) string {
	switch health {
	case engine.HealthPending:
		return MutedValueStyle.Render("--")
	case engine.HealthOK:
		return OnlineStyle.Render("OK")
	case engine.HealthTimeout:
		return FailedStyle.Render("TIMEOUT")
	case engine.HealthDNS:
		return FailedStyle.Render("DNS")
	default:
		return FailedStyle.Render("ERROR")
	}
}
