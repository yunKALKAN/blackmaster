package intent

// NewCLIIntent creates an Intent from a CLI command.
func NewCLIIntent(action, target, actor string) *Intent {
	return New(
		"cli-"+action,
		action,
		target,
		actor,
	)
}
