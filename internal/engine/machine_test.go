package engine

import (
	"slices"
	"testing"
)

func TestMachinePlan(t *testing.T) {
	for _, test := range []struct {
		machines []machine
		want     []string
		refuse   bool
	}{
		{nil, []string{"init", "start-vm"}, false},
		{[]machine{{Name: "other", Running: true}}, []string{"init", "start-vm"}, false},
		{[]machine{{Name: "gocker", VMType: "wsl"}}, []string{"start-vm"}, false},
		{[]machine{{Name: "gocker", Starting: true}}, nil, false},
		{[]machine{{Name: "gocker", Running: true}}, nil, false},
		{[]machine{{Name: "gocker", Rootful: true}}, nil, true},
		{[]machine{{Name: "gocker", VMType: "hyperv"}}, nil, true},
	} {
		got, err := machineActions(test.machines, "windows")
		if (err != nil) != test.refuse || !slices.Equal(got, test.want) {
			t.Errorf("%v returned %v %v", test.machines, got, err)
		}
	}
}
