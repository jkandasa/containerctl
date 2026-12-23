package cmd

import "testing"

func TestRemoveSelectAll(t *testing.T) {
	// --all alone matches bare remove: unfiltered, so host containers that
	// are no longer in the stack are still removed.
	if removeSelectAll(true, nil, nil) {
		t.Fatal("--all alone must stay unfiltered")
	}
	if removeSelectAll(false, nil, nil) {
		t.Fatal("bare remove must stay unfiltered")
	}
	if !removeSelectAll(true, []string{"web"}, nil) {
		t.Fatal("--all with names must keep the name filter")
	}
	if !removeSelectAll(true, nil, []string{"tier=web"}) {
		t.Fatal("--all with labels must keep the label filter")
	}
	if removeSelectAll(false, []string{"web"}, nil) {
		t.Fatal("names without --all must not set all")
	}
}

func TestLifecycleCommandNames(t *testing.T) {
	names := map[string]bool{}
	for _, c := range rootCmd.Commands() {
		names[c.Name()] = true
	}
	for _, want := range []string{"remove", "recreate", "restart"} {
		if !names[want] {
			t.Errorf("missing command %q", want)
		}
	}
	if names["down"] {
		t.Error("down command still registered")
	}
	port := statusCmd.Flags().Lookup("port")
	if port == nil || port.Shorthand != "p" || port.DefValue != "false" {
		t.Fatalf("status --port/-p = %#v", port)
	}
}
