package detect

// terraformVersionFile reads .terraform-version, the Terraform version file used by tfenv.
type terraformVersionFile struct{}

func (terraformVersionFile) Match(name string) bool { return name == ".terraform-version" }

func (terraformVersionFile) Detect(file string, data []byte) ([]Finding, error) {
	value, line := firstLine(data)
	if value == "" {
		return nil, nil
	}
	return []Finding{pinnedFinding("terraform", value, Pinned(value), file, line)}, nil
}
