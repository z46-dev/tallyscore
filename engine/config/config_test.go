package config

import (
	"path/filepath"
	"testing"
)

func TestInitLoadsConfiguredUsers(t *testing.T) {
	if err := Init(filepath.Join("..", "..", "config.json")); err != nil {
		t.Fatal(err)
	}

	var administrator *UserConfig
	if administrator = Conf.Users["admin"]; administrator == nil {
		t.Fatal("admin default user was not parsed")
	}

	if administrator.Password == "" || !administrator.Grader {
		t.Fatal("admin password or grader setting was not parsed")
	}

	if user := Conf.Users["team1"]; user == nil || len(user.Teams) != 1 || user.Teams[0] != "team1" {
		t.Fatal("team user assignment was not parsed")
	}
}
