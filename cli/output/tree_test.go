// Copyright 2026 matter-cli contributors
// SPDX-License-Identifier: Apache-2.0

package output

import (
	"strings"
	"testing"

	"github.com/p0fi/matter-cli/internal/store"
)

func TestEndpointDeviceTypes(t *testing.T) {
	const light, control = "#FFF8E1", "#E8F5E9"
	for _, tt := range []struct {
		id          uint32
		name, color string
	}{
		{0x000F, "Generic Switch", control},
		{0x0011, "Power Source", "#F5F5F5"},
		{0x0103, "On/Off Light Switch", control},
		{0x0104, "Dimmer Switch", control},
		{0x0105, "Color Dimmer Switch", control},
		{0x010A, "On/Off Plug-in Unit", light},
		{0x010B, "Dimmable Plug-in Unit", light},
		{0x010C, "Color Temperature Light", light},
		{0x010D, "Extended Color Light", light},
	} {
		dt := store.DeviceType{ID: tt.id}
		if got := epDeviceType(dt); !strings.Contains(got, tt.name+" (") {
			t.Errorf("0x%04X: got %q, want %s", tt.id, got, tt.name)
		}
		if got := epCategoryColor(TreeEndpoint{DeviceTypes: []store.DeviceType{dt}}); got != tt.color {
			t.Errorf("0x%04X: got color %s, want %s", tt.id, got, tt.color)
		}
	}
}
