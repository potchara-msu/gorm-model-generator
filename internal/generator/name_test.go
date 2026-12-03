package generator

import "testing"

func TestSingularGoName(t *testing.T) {
	cases := map[string]string{
		"departments": "Department",
		"employees":   "Employee",
		"categories":  "Category",
		"people":      "Person",
		"statuses":    "Status",
		"status":      "Status",
		"company":     "Company",
		"order_items": "OrderItem",
		"users":       "User",
		"user":        "User",
	}
	for in, want := range cases {
		if got := singularGoName(in); got != want {
			t.Errorf("singularGoName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPluralGoName(t *testing.T) {
	cases := map[string]string{
		"departments": "Departments",
		"employees":   "Employees",
		"categories":  "Categories",
		"people":      "People",
		"person":      "People",
		"statuses":    "Statuses",
		"status":      "Statuses",
		"company":     "Companies",
		"order_items": "OrderItems",
	}
	for in, want := range cases {
		if got := pluralGoName(in); got != want {
			t.Errorf("pluralGoName(%q) = %q, want %q", in, got, want)
		}
	}
}
