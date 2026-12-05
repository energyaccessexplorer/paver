package main

import "testing"

func TestStagingInstanceRoutes(t *testing.T) {
	for _, path := range []string{"/deploy/staging", "/deploy/staging/departer", "/deploy/EAE-520", "/deploy/EAE-520/departer"} {
		if !deploy_path_re.MatchString(path) {
			t.Errorf("deploy route does not accept %s", path)
		}
	}

	for _, path := range []string{"/deploy/production", "/deploy/staging/other", "/EAE-520/paver/commit"} {
		if deploy_path_re.MatchString(path) {
			t.Errorf("deploy route unexpectedly accepts %s", path)
		}
	}

	for _, path := range []string{"/staging/paver/commit", "/staging/departer/commit", "/EAE-520/paver/commit"} {
		if !ticket_path_re.MatchString(path) {
			t.Errorf("proxy route does not accept %s", path)
		}
	}

	for _, path := range []string{"/staging/departer/builds/x.zip", "/EAE-520/departer/builds/x.zip"} {
		if !departer_builds_re.MatchString(path) {
			t.Errorf("build route does not accept %s", path)
		}
	}
}
