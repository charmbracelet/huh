package huh

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestFormLayouts(t *testing.T) {
	labels := []string{"Alpha", "Bravo", "Charlie", "Delta"}
	labelPattern := regexp.MustCompile(strings.Join(labels, "|"))
	cases := []struct {
		name     string
		layout   Layout
		wantRows []string
	}{
		{name: "default", layout: LayoutDefault, wantRows: []string{"Alpha"}},
		{name: "stack", layout: LayoutStack, wantRows: labels},
		{name: "columns", layout: LayoutColumns(2), wantRows: []string{"Alpha Bravo"}},
		{name: "grid", layout: LayoutGrid(2, 2), wantRows: []string{"Alpha Bravo", "Charlie Delta"}},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var groups []*Group
			for _, label := range labels {
				groups = append(groups, NewGroup(NewInput().Title(label)))
			}
			form := NewForm(groups...).WithLayout(tt.layout).WithWidth(64).WithShowHelp(false)
			form.Update(form.Init())

			var rows []string
			view := viewModel(form)
			for _, line := range strings.Split(view, "\n") {
				if row := labelPattern.FindAllString(line, -1); len(row) > 0 {
					rows = append(rows, strings.Join(row, " "))
				}
			}
			if !slices.Equal(rows, tt.wantRows) {
				t.Fatalf("visible groups by row = %q, want %q\nform view:\n%s", rows, tt.wantRows, view)
			}
		})
	}
}
