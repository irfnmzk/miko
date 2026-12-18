package worktree

import "testing"

func TestAGitHubRepositoryIsGivenAsOwnerAndName(t *testing.T) {
	source, name, err := ParseRepo("irfnmzk/miko")

	if err != nil || source != "https://github.com/irfnmzk/miko.git" || name != "miko" {
		t.Fatalf("got %q, %q, %v", source, name, err)
	}
}

func TestCloneURLsKeepTheirSourceAndUseTheirLastPartAsName(t *testing.T) {
	for _, url := range []string{"https://gitlab.com/team/api.git", "git@github.com:team/api.git", "ssh://git@host/team/api"} {
		source, name, err := ParseRepo(url)
		if err != nil || source != url || name != "api" {
			t.Fatalf("%s: got %q, %q, %v", url, source, name, err)
		}
	}
}

func TestLocalFoldersAndNonsenseAreNotRepositories(t *testing.T) {
	for _, repo := range []string{"", "miko", "../secret", "file:///home/miko/app", "/srv/app.git"} {
		if _, _, err := ParseRepo(repo); err == nil {
			t.Fatalf("expected %q refused", repo)
		}
	}
}

func TestSlugsBecomeShortMikoBranches(t *testing.T) {
	cases := map[string]string{
		"Fix login redirect": "miko/fix-login-redirect",
		"miko/fix-login":     "miko/fix-login",
		"  ../../Main!! ":    "miko/main",
		"a very long slug that goes on and on past forty": "miko/a-very-long-slug-that-goes-on-and-on-pas",
	}
	for slug, want := range cases {
		if got, err := branchOf(slug); err != nil || got != want {
			t.Fatalf("%q: got %q, %v", slug, got, err)
		}
	}
	if _, err := branchOf("!!!"); err == nil {
		t.Fatal("expected an empty slug refused")
	}
}

func TestAWorktreeIsClosedByItsNameToo(t *testing.T) {
	for _, repo := range []string{"miko", "irfnmzk/miko", "https://github.com/irfnmzk/miko.git"} {
		if name, err := nameToClose(repo); err != nil || name != "miko" {
			t.Fatalf("%q: got %q, %v", repo, name, err)
		}
	}
}
