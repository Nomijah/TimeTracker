package main

import "testing"

func TestGreet(t *testing.T) {
	got := (&GreetService{}).Greet("Ada")
	if got != "Hello Ada!" {
		t.Errorf("Greet = %q", got)
	}
}
