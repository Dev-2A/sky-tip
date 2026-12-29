package main

import "testing"

func TestGreeting(t *testing.T) {
	got := greeting("커서")
	want := "안녕, 커서! Go 준비 완료 💙"

	if got != want {
		t.Errorf("greeting() = %q, 기대한 값 = %q", got, want)
	}
}
