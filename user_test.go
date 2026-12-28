package main

import "testing"

func TestNewUser(t *testing.T) {

	var tests = []struct {
		name   string
		result *User
		err    error
	}{
		{name: "demo", result: &User{name: "demo"}},
	}

	for i, test := range tests {
		u, _ := newUser(test.name)

		if u.name != test.result.name {
			t.Errorf("#%d: newUser(%s).name = %s, want %s",
				i, test.name, u.name, test.result.name)
		}

		if u.lastPostID != test.result.lastPostID {
			t.Errorf("#%d: newUser(%s).lastPostID = %d, want %d",
				i, test.name, u.lastPostID, test.result.lastPostID)
		}

		if u.highestPostID != test.result.highestPostID {
			t.Errorf("#%d: newUser(%s).highestPostID = %d, want %d",
				i, test.name, u.highestPostID, test.result.highestPostID)
		}
	}
}

func TestUserGetStatusCounters(t *testing.T) {
	u := &User{name: "demo", status: Downloading, filesFound: 3, filesProcessed: 2}
	if got, want := u.GetStatus(), "demo - Downloading ( 2/3 )"; got != want {
		t.Errorf("GetStatus() = %q, want %q", got, want)
	}
}
