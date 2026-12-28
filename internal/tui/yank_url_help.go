package tui

func pullRequestYankHelpEntry(resolver keybindingLabelResolver, scope string) helpEntry {
	return helpEntry{
		Key:         resolver.resolvedKeysOrFallback("alt+shift+y", keybindingActionID{scope: scope, action: "copy_pull_request_url"}),
		Description: "Copy PR URL",
	}
}
