package harness

type Readiness struct {
	Name           string
	Installed      bool
	SignedIn       bool
	Account        string
	InstallCommand string
	SignInCommand  string
}
