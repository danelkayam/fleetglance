package ui

import (
	"fleetglance/internal/console/ui/components"

	tea "charm.land/bubbletea/v2"
)

func (m Model) View() tea.View {
	view := tea.NewView(components.Render(m.componentModel()))
	view.AltScreen = true
	return view
}

func (m Model) componentModel() components.Model {
	summary := m.summary()
	ships := make([]components.Ship, 0, len(m.shipNames))
	for _, name := range m.shipNames {
		ship := m.ships[name]
		ships = append(ships, components.Ship{
			Name:      name,
			Telemetry: ship.telemetry,
			Status:    ship.status,
		})
	}

	return components.Model{
		Width:  m.width,
		Height: m.height,
		Now:    m.now,
		Summary: components.Summary{
			HealthyShips:      summary.healthyShips,
			TotalShips:        summary.totalShips,
			RunningContainers: summary.runningContainers,
			TotalContainers:   summary.totalContainers,
		},
		Ships: ships,
	}
}
