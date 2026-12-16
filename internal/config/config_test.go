package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/l-lin/lazygh/internal/story"
	"github.com/l-lin/lazygh/internal/theme"
)

func TestDefaultPath_GivenXDGConfigHome_WhenBuildingTheDefaultConfigPath_ThenItUsesTheXDGConfigDirectory(t *testing.T) {
	homeDirectory := filepath.Join(string(filepath.Separator), "tmp", "alice")
	xdgConfigHome := filepath.Join(string(filepath.Separator), "var", "config-root")

	actual := DefaultPath(homeDirectory, xdgConfigHome)

	expected := filepath.Join(xdgConfigHome, "lazygh", "config.toml")
	if actual != expected {
		t.Fatalf("expected default path %q, actual %q", expected, actual)
	}
}

func TestDefaultPath_GivenNoXDGConfigHome_WhenBuildingTheDefaultConfigPath_ThenItFallsBackToTheHomeConfigDirectory(t *testing.T) {
	homeDirectory := filepath.Join(string(filepath.Separator), "tmp", "alice")

	actual := DefaultPath(homeDirectory, "")

	expected := filepath.Join(homeDirectory, ".config", "lazygh", "config.toml")
	if actual != expected {
		t.Fatalf("expected default path %q, actual %q", expected, actual)
	}
}

func TestDefaultCachePath_GivenXDGDataHome_WhenBuildingTheDefaultCachePath_ThenItUsesTheXDGDataDirectory(t *testing.T) {
	homeDirectory := filepath.Join(string(filepath.Separator), "tmp", "alice")
	xdgDataHome := filepath.Join(string(filepath.Separator), "var", "data")

	actual := DefaultCachePath(homeDirectory, xdgDataHome)

	expected := filepath.Join(xdgDataHome, "lazygh", "cache.sqlite3")
	if actual != expected {
		t.Fatalf("expected cache path %q, actual %q", expected, actual)
	}
}

func TestDefaultCachePath_GivenNoXDGDataHome_WhenBuildingTheDefaultCachePath_ThenItFallsBackToTheHomeDataDirectory(t *testing.T) {
	homeDirectory := filepath.Join(string(filepath.Separator), "tmp", "alice")

	actual := DefaultCachePath(homeDirectory, "")

	expected := filepath.Join(homeDirectory, ".local", "share", "lazygh", "cache.sqlite3")
	if actual != expected {
		t.Fatalf("expected cache path %q, actual %q", expected, actual)
	}
}

func TestLoad_GivenMissingConfigFile_WhenLoading_ThenItReturnsAnEmptyConfig(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.toml")

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	if len(actual.Keymaps) != 0 {
		t.Fatalf("expected no keymaps, actual %+v", actual.Keymaps)
	}
}

func TestLoad_GivenScopedKeymapOverrides_WhenLoading_ThenItPreservesTheConfiguredValues(t *testing.T) {
	configPath := given_configFile(t, `
[keymaps.global]
quit = "ctrl+x"

[keymaps.pull_requests]
open_detail = ["o", "enter"]
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{Keymaps: KeymapOverrides{
		"global": {
			"quit": {"ctrl+x"},
		},
		"pull_requests": {
			"open_detail": {"o", "enter"},
		},
	}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenInvalidKeymapEntryTypes_WhenLoading_ThenItIgnoresOnlyTheBadEntries(t *testing.T) {
	configPath := given_configFile(t, `
[keymaps.pull_requests]
open_detail = 1
copy_pull_request_url = ["y", 2]
comment_on_pull_request = "c"
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{Keymaps: KeymapOverrides{
		"pull_requests": {
			"comment_on_pull_request": {"c"},
		},
	}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenPullRequestSearchesAndGlobalRefresh_WhenLoading_ThenItNormalizesTheNestedConfig(t *testing.T) {
	configPath := given_configFile(t, `
[pull_requests]
refresh = "10m"

[[pull_requests.searches]]
label = "Mine"
flags = ["--author", "@me", "--state", "open"]
auto_refresh = false

[[pull_requests.searches]]
label = "Escalated"
flags = "--search \"label:escalated state:open\" --sort updated --order desc"
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := PullRequestConfig{
		Refresh: 10 * time.Minute,
		Searches: []PullRequestSearch{
			{Label: "Mine", Command: []string{"search", "prs", "--author", "@me", "--state", "open"}, AutoRefresh: false},
			{Label: "Escalated", Command: []string{"search", "prs", "--search", "label:escalated state:open", "--sort", "updated", "--order", "desc"}, AutoRefresh: true},
		},
		PastedPRs: PastedPullRequestConfig{},
	}
	if !reflect.DeepEqual(actual.PullRequests, expected) {
		t.Fatalf("expected pull request config %+v, actual %+v", expected, actual.PullRequests)
	}
}

func TestLoad_GivenManualOrInvalidGlobalRefresh_WhenLoading_ThenItUsesManualMode(t *testing.T) {
	for _, refresh := range []string{"manual", " MaNuAl ", "not-a-duration", "0s", "-1m", "PT10M"} {
		t.Run(refresh, func(t *testing.T) {
			configPath := given_configFile(t, "[pull_requests]\nrefresh = \""+refresh+"\"\n")
			actual, actualErr := when_loading(configPath)
			then_noError(t, actualErr)
			if actual.PullRequests.Refresh != 0 {
				t.Fatalf("expected manual refresh, actual %s", actual.PullRequests.Refresh)
			}
		})
	}
}

func TestLoad_GivenNonStringGlobalRefresh_WhenLoading_ThenItUsesManualMode(t *testing.T) {
	configPath := given_configFile(t, "[pull_requests]\nrefresh = 10\n")
	actual, actualErr := when_loading(configPath)
	then_noError(t, actualErr)
	if actual.PullRequests.Refresh != 0 {
		t.Fatalf("expected manual refresh, actual %s", actual.PullRequests.Refresh)
	}
}

func TestLoad_GivenLegacyPerSearchRefresh_WhenLoading_ThenItIgnoresTheObsoleteKey(t *testing.T) {
	configPath := given_configFile(t, `
[[pull_requests.searches]]
label = "Mine"
flags = ["--author", "@me"]
refresh = "1h"
`)
	actual, actualErr := when_loading(configPath)
	then_noError(t, actualErr)
	if actual.PullRequests.Refresh != 0 || len(actual.PullRequests.Searches) != 1 || !actual.PullRequests.Searches[0].AutoRefresh {
		t.Fatalf("expected legacy search refresh to be ignored, actual %+v", actual.PullRequests)
	}
}

func TestLoad_GivenInvalidAutoRefreshValues_WhenLoading_ThenItDefaultsThemToEnabled(t *testing.T) {
	configPath := given_configFile(t, `
[pull_requests.pasted_prs]
auto_refresh = "yes"

[[pull_requests.searches]]
label = "Mine"
flags = ["--author", "@me"]
auto_refresh = "yes"
`)
	actual, actualErr := when_loading(configPath)
	then_noError(t, actualErr)
	if !actual.PullRequests.PastedPRs.AutoRefresh || !actual.PullRequests.Searches[0].AutoRefresh {
		t.Fatalf("expected invalid auto-refresh values to enable refresh, actual %+v", actual.PullRequests)
	}
}

func TestLoad_GivenExplicitPastedAutoRefreshFalse_WhenLoading_ThenItPreservesFalse(t *testing.T) {
	configPath := given_configFile(t, "[pull_requests.pasted_prs]\nauto_refresh = false\n")
	actual, actualErr := when_loading(configPath)
	then_noError(t, actualErr)
	if actual.PullRequests.PastedPRs.AutoRefresh {
		t.Fatal("expected explicit pasted auto-refresh false to remain disabled")
	}
}

func TestConfig_ResolvedPullRequestConfig_GivenAnEmptyConfig_WhenResolving_ThenItUsesTheGlobalAndNestedDefaults(t *testing.T) {
	actual := (Config{}).ResolvedPullRequestConfig()
	if actual.Refresh != 0 || !actual.PastedPRs.AutoRefresh {
		t.Fatalf("expected manual global refresh and enabled pasted refresh, actual %+v", actual)
	}
	if !reflect.DeepEqual(actual.Searches, DefaultPullRequestSearches()) {
		t.Fatalf("expected default searches %+v, actual %+v", DefaultPullRequestSearches(), actual.Searches)
	}
}

func TestConfig_ResolvedPullRequestConfig_GivenAnExplicitPastedFalse_WhenResolving_ThenItPreservesFalse(t *testing.T) {
	subject := Config{PullRequests: PullRequestConfig{PastedPRs: PastedPullRequestConfig{autoRefreshConfigured: true}}}
	actual := subject.ResolvedPullRequestConfig()
	if actual.PastedPRs.AutoRefresh {
		t.Fatal("expected explicit pasted auto-refresh false to remain disabled")
	}
}

func TestDefaultPullRequestSearches_WhenReadingDefaults_ThenEverySearchIsEnabled(t *testing.T) {
	for _, search := range DefaultPullRequestSearches() {
		if !search.AutoRefresh {
			t.Fatalf("expected default search %q to enable auto-refresh", search.Label)
		}
	}
}

func TestLoad_GivenLegacyPullRequestSearchCommands_WhenLoading_ThenItNormalizesThemToSearchPRs(t *testing.T) {
	configPath := given_configFile(t, `
[[pull_requests.searches]]
label = "Mine"
command = ["search", "prs", "--author", "@me", "--state", "open"]

[[pull_requests.searches]]
label = "Reviewed"
command = ["pr", "list", "--search", "reviewed-by:@me status:open"]
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{PullRequests: PullRequestConfig{
		Searches: []PullRequestSearch{
			{Label: "Mine", Command: []string{"search", "prs", "--author", "@me", "--state", "open"}, AutoRefresh: true},
			{Label: "Reviewed", Command: []string{"search", "prs", "--search", "reviewed-by:@me status:open"}, AutoRefresh: true},
		},
		PastedPRs: PastedPullRequestConfig{},
	}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenThemeOverrides_WhenLoading_ThenItPreservesOnlyTheValidConfiguredColors(t *testing.T) {
	configPath := given_configFile(t, `
[theme]
active_border = " #7E9CD8 "
inactive_border = "#54546D"
selected_line_background = "wrong"
markdown_heading = "#1F1F28"
pull_request_reference = "#656D76"
pull_request_title = "#111827"
success = "#7FB069"
success_background = "#D7E8D0"
comment_author_badge = "#4D699B"
pending_background = "broken"
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{Theme: theme.Palette{
		ActiveBorderHex:         "#7E9CD8",
		InactiveBorderHex:       "#54546D",
		MarkdownHeadingHex:      "#1F1F28",
		PullRequestReferenceHex: "#656D76",
		PullRequestTitleHex:     "#111827",
		SuccessHex:              "#7FB069",
		SuccessBackgroundHex:    "#D7E8D0",
		CommentAuthorBadgeHex:   "#4D699B",
	}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenThemePresetAndOverrides_WhenLoading_ThenItPreservesThePresetAndValidConfiguredColors(t *testing.T) {
	configPath := given_configFile(t, `
[theme]
preset = " Kanagawa-Dark "
active_border = " #7E9CD8 "
background = "broken"
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{ThemePreset: "kanagawa-dark", Theme: theme.Palette{ActiveBorderHex: "#7E9CD8"}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenThemeSyntaxStyleOverrides_WhenLoading_ThenItPreservesOnlyTheValidConfiguredStyles(t *testing.T) {
	configPath := given_configFile(t, `
[theme]
syntax_keyword_style = [" bold ", "underline", "BOLD", "loud"]
syntax_function_style = []
syntax_comment_style = [" italic "]
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{Theme: theme.Palette{
		SyntaxKeywordStyle:  []string{theme.TextStyleBold, theme.TextStyleUnderline},
		SyntaxFunctionStyle: []string{},
		SyntaxCommentStyle:  []string{theme.TextStyleItalic},
	}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenAnInvalidThemePreset_WhenLoading_ThenItIgnoresIt(t *testing.T) {
	configPath := given_configFile(t, `
[theme]
preset = "solarized"
active_border = "#7E9CD8"
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{Theme: theme.Palette{ActiveBorderHex: "#7E9CD8"}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenStoryReviewSettings_WhenLoading_ThenItPreservesTheConfiguredAgentCommandAndPrompt(t *testing.T) {
	configPath := given_configFile(t, `
[story_review]
agent_command = ["pi", "-p", "@{{prompt_file}}"]
prompt = "Tell the story with dry professionalism."
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{StoryReview: story.Config{
		AgentCommand: []string{"pi", "-p", "@{{prompt_file}}"},
		Prompt:       "Tell the story with dry professionalism.",
	}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenDisplayRepositoryStyle_WhenLoading_ThenItPreservesTheNormalizedConfiguredValue(t *testing.T) {
	configPath := given_configFile(t, `
[display]
repository_style = " Name "
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{Display: DisplayConfig{RepositoryStyle: RepositoryStyleName}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenInvalidDisplayRepositoryStyle_WhenLoading_ThenItIgnoresTheBadValue(t *testing.T) {
	configPath := given_configFile(t, `
[display]
repository_style = " owner/repo "
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenLinksOpenCommand_WhenLoading_ThenItPreservesTheConfiguredCommand(t *testing.T) {
	configPath := given_configFile(t, `
[links]
open_command = ["open", "-a", "Safari"]
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{Links: LinksConfig{OpenCommand: []string{"open", "-a", "Safari"}}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenCacheSettings_WhenLoading_ThenItPreservesTheConfiguredCachePath(t *testing.T) {
	configPath := given_configFile(t, `
[cache]
path = " /tmp/lazygh/prs.sqlite3 "
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{Cache: CacheConfig{Path: "/tmp/lazygh/prs.sqlite3"}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenAnInvalidCachePathType_WhenLoading_ThenItIgnoresTheBadValue(t *testing.T) {
	configPath := given_configFile(t, `
[cache]
path = 7
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	if actual.Cache.Path != "" {
		t.Fatalf("expected an empty cache path, actual %q", actual.Cache.Path)
	}
}

func TestLoad_GivenInvalidPullRequestSearchEntries_WhenLoading_ThenItIgnoresOnlyTheBadEntries(t *testing.T) {
	configPath := given_configFile(t, `
[[pull_requests.searches]]
label = "   "
flags = ["--author", "@me"]

[[pull_requests.searches]]
label = "Valid"
flags = ["--review-requested", "@me", "--state", "open"]

[[pull_requests.searches]]
label = "Broken"
flags = 1
`)

	actual, actualErr := when_loading(configPath)

	then_noError(t, actualErr)
	expected := Config{PullRequests: PullRequestConfig{
		Searches: []PullRequestSearch{{
			Label:       "Valid",
			Command:     []string{"search", "prs", "--review-requested", "@me", "--state", "open"},
			AutoRefresh: true,
		}},
		PastedPRs: PastedPullRequestConfig{},
	}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestDefaultPullRequestSearches_WhenReadingDefaults_ThenTheySortByLastUpdatedDescendingWithoutJSONFlags(t *testing.T) {
	actual := DefaultPullRequestSearches()

	expected := []PullRequestSearch{
		{Label: "My PRs", Command: []string{"search", "prs", "--author", "@me", "--sort", "updated", "--order", "desc", "--state", "open"}, AutoRefresh: true},
		{Label: "My reviews", Command: []string{"search", "prs", "--reviewed-by", "@me", "--limit", "100", "--sort", "updated", "--order", "desc", "--state", "open"}, AutoRefresh: true},
		{Label: "Requested", Command: []string{"search", "prs", "--review-requested", "@me", "--limit", "100", "--sort", "updated", "--order", "desc", "--state", "open"}, AutoRefresh: true},
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected searches %+v, actual %+v", expected, actual)
	}
}

func TestConfig_ResolvedPullRequestSearches_GivenAnEmptyConfiguredList_WhenResolving_ThenItFallsBackToDefaults(t *testing.T) {
	subject := Config{}

	actual := subject.ResolvedPullRequestSearches()

	expected := DefaultPullRequestSearches()
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected searches %+v, actual %+v", expected, actual)
	}
}

func TestConfig_ResolvedTheme_GivenNoConfiguredTheme_WhenResolving_ThenItFallsBackToTheDefaultPalette(t *testing.T) {
	subject := Config{}

	actual := subject.ResolvedTheme()

	expected := theme.DefaultPalette()
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected palette %+v, actual %+v", expected, actual)
	}
}

func TestConfig_ResolvedTheme_GivenThemePreset_WhenResolving_ThenItUsesThatPresetBase(t *testing.T) {
	subject := Config{ThemePreset: "kanagawa-dark"}

	actual := subject.ResolvedTheme()

	if actual.BackgroundHex != "#1F1F28" {
		t.Fatalf("expected background color %q, actual %q", "#1F1F28", actual.BackgroundHex)
	}
	if actual.ActiveTextHex != "#DCD7BA" {
		t.Fatalf("expected active text color %q, actual %q", "#DCD7BA", actual.ActiveTextHex)
	}
}

func TestLoad_GivenMermaidSetting_WhenResolvingDisplay_ThenOnlyFalseDisablesRendering(t *testing.T) {
	for value, expected := range map[string]bool{"": false, "true": false, "false": true, `"false"`: false} {
		contents := "[display]\n"
		if value != "" {
			contents += "mermaid = " + value + "\n"
		}
		config, err := when_loading(given_configFile(t, contents))
		then_noError(t, err)
		if actual := config.ResolvedDisplay().MermaidDisabled; actual != expected {
			t.Errorf("mermaid=%q: disabled=%v, expected %v", value, actual, expected)
		}
	}
}

func TestLoad_GivenNotificationsViewSetting_WhenLoading_ThenItPreservesOnlyABooleanOptIn(t *testing.T) {
	testCases := []struct {
		name     string
		contents string
		expected DisplayConfig
	}{
		{
			name:     "enabled",
			contents: "[display]\nnotifications_view = true\n",
			expected: DisplayConfig{NotificationsView: true},
		},
		{
			name:     "disabled",
			contents: "[display]\nnotifications_view = false\n",
			expected: DisplayConfig{},
		},
		{
			name:     "invalid",
			contents: "[display]\nnotifications_view = \"true\"\n",
			expected: DisplayConfig{},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			configPath := given_configFile(t, testCase.contents)

			actual, actualErr := when_loading(configPath)

			then_noError(t, actualErr)
			if !reflect.DeepEqual(actual.Display, testCase.expected) {
				t.Fatalf("expected display config %+v, actual %+v", testCase.expected, actual.Display)
			}
		})
	}
}

func TestConfig_ResolvedDisplay_GivenConfiguredNotificationsView_WhenResolving_ThenItKeepsTheOptIn(t *testing.T) {
	subject := Config{Display: DisplayConfig{NotificationsView: true}}

	actual := subject.ResolvedDisplay()

	expected := DisplayConfig{RepositoryStyle: RepositoryStyleOwnerName, NotificationsView: true}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected resolved display config %+v, actual %+v", expected, actual)
	}
}

func TestConfig_ResolvedDisplay_GivenMissingNotificationsView_WhenResolving_ThenItDisablesTheView(t *testing.T) {
	actual := (Config{}).ResolvedDisplay()

	expected := DisplayConfig{RepositoryStyle: RepositoryStyleOwnerName}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected resolved display config %+v, actual %+v", expected, actual)
	}
}

func TestConfig_ResolvedDisplay_GivenConfiguredAndInvalidStyles_WhenResolving_ThenItNormalizesOrFallsBackToOwnerName(t *testing.T) {
	testCases := []struct {
		name     string
		subject  Config
		expected DisplayConfig
	}{
		{
			name:     "configured short style",
			subject:  Config{Display: DisplayConfig{RepositoryStyle: " NAME "}},
			expected: DisplayConfig{RepositoryStyle: RepositoryStyleName},
		},
		{
			name:     "blank style",
			subject:  Config{Display: DisplayConfig{RepositoryStyle: "   "}},
			expected: DisplayConfig{RepositoryStyle: RepositoryStyleOwnerName},
		},
		{
			name:     "invalid style",
			subject:  Config{Display: DisplayConfig{RepositoryStyle: "owner/repo"}},
			expected: DisplayConfig{RepositoryStyle: RepositoryStyleOwnerName},
		},
		{
			name:     "missing style",
			subject:  Config{},
			expected: DisplayConfig{RepositoryStyle: RepositoryStyleOwnerName},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := testCase.subject.ResolvedDisplay()
			if !reflect.DeepEqual(actual, testCase.expected) {
				t.Fatalf("expected resolved display config %+v, actual %+v", testCase.expected, actual)
			}
		})
	}
}

func TestResolveLinksConfig_GivenNoConfiguredOpenCommandOnDarwin_WhenResolving_ThenItUsesOpen(t *testing.T) {
	actual := resolveLinksConfigForGOOS(LinksConfig{}, "darwin")

	expected := LinksConfig{OpenCommand: []string{"open"}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected links config %+v, actual %+v", expected, actual)
	}
}

func TestResolveLinksConfig_GivenNoConfiguredOpenCommandOnLinux_WhenResolving_ThenItUsesXDGOpen(t *testing.T) {
	actual := resolveLinksConfigForGOOS(LinksConfig{}, "linux")

	expected := LinksConfig{OpenCommand: []string{"xdg-open"}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected links config %+v, actual %+v", expected, actual)
	}
}

func TestResolveLinksConfig_GivenAConfiguredOpenCommand_WhenResolving_ThenItKeepsTheConfiguredCommand(t *testing.T) {
	actual := resolveLinksConfigForGOOS(LinksConfig{OpenCommand: []string{"open", "-a", "Firefox"}}, "linux")

	expected := LinksConfig{OpenCommand: []string{"open", "-a", "Firefox"}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected links config %+v, actual %+v", expected, actual)
	}
}

func TestConfig_ResolvedLinks_GivenConfiguredLinks_WhenResolving_ThenItDelegatesToTheNormalizedLinksConfig(t *testing.T) {
	subject := Config{Links: LinksConfig{OpenCommand: []string{" open ", " -a ", " Firefox "}}}

	actual := subject.ResolvedLinks()

	expected := LinksConfig{OpenCommand: []string{"open", "-a", "Firefox"}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected links config %+v, actual %+v", expected, actual)
	}
}

func TestFormatGHCommand_GivenTrimmedArguments_WhenFormatting_ThenItPrefixesGHAndPreservesTheNormalizedArguments(t *testing.T) {
	actual := FormatGHCommand([]string{" pr ", " list ", " --limit ", " 50 "})

	expected := "gh pr list --limit 50"
	if actual != expected {
		t.Fatalf("expected formatted command %q, actual %q", expected, actual)
	}
}

func TestFormatGHCommand_GivenABlankArgument_WhenFormatting_ThenItFallsBackToTheBareExecutableName(t *testing.T) {
	actual := FormatGHCommand([]string{"pr", "", "list"})

	expected := "gh"
	if actual != expected {
		t.Fatalf("expected formatted command %q, actual %q", expected, actual)
	}
}

func TestFormatGHCommand_GivenNoArguments_WhenFormatting_ThenItReturnsTheBareExecutableName(t *testing.T) {
	actual := FormatGHCommand(nil)

	expected := "gh"
	if actual != expected {
		t.Fatalf("expected formatted command %q, actual %q", expected, actual)
	}
}

func TestConfig_ResolvedStoryReview_GivenNoConfiguredPrompt_WhenResolving_ThenItFallsBackToTheDefaultPrompt(t *testing.T) {
	subject := Config{}

	actual := subject.ResolvedStoryReview()

	if len(actual.AgentCommand) != 0 {
		t.Fatalf("expected no agent command, actual %v", actual.AgentCommand)
	}
	if actual.Prompt != story.DefaultPrompt() {
		t.Fatalf("expected default prompt %q, actual %q", story.DefaultPrompt(), actual.Prompt)
	}
}

func TestConfig_ResolvedCache_GivenNoConfiguredPath_WhenResolving_ThenItUsesTheXDGDataDirectory(t *testing.T) {
	t.Setenv("HOME", filepath.Join(string(filepath.Separator), "tmp", "alice"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(string(filepath.Separator), "var", "cache-root"))
	subject := Config{}

	actual, actualErr := subject.ResolvedCache()

	then_noError(t, actualErr)
	expected := CacheConfig{Path: filepath.Join(string(filepath.Separator), "var", "cache-root", "lazygh", "cache.sqlite3")}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected cache config %+v, actual %+v", expected, actual)
	}
}

func TestConfig_ResolvedCache_GivenNoConfiguredPathAndNoXDGDataHome_WhenResolving_ThenItFallsBackToTheHomeDataDirectory(t *testing.T) {
	t.Setenv("HOME", filepath.Join(string(filepath.Separator), "tmp", "alice"))
	t.Setenv("XDG_DATA_HOME", "")
	subject := Config{}

	actual, actualErr := subject.ResolvedCache()

	then_noError(t, actualErr)
	expected := CacheConfig{Path: filepath.Join(string(filepath.Separator), "tmp", "alice", ".local", "share", "lazygh", "cache.sqlite3")}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected cache config %+v, actual %+v", expected, actual)
	}
}

func TestConfig_ResolvedCache_GivenAConfiguredPath_WhenResolving_ThenItKeepsTheConfiguredLocation(t *testing.T) {
	subject := Config{Cache: CacheConfig{Path: "/tmp/lazygh/custom.sqlite3"}}

	actual, actualErr := subject.ResolvedCache()

	then_noError(t, actualErr)
	expected := CacheConfig{Path: "/tmp/lazygh/custom.sqlite3"}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected cache config %+v, actual %+v", expected, actual)
	}
}

func TestLoadDefault_GivenXDGConfigHome_WhenLoading_ThenItUsesTheXDGConfigLocation(t *testing.T) {
	homeDirectory := t.TempDir()
	xdgConfigHome := filepath.Join(t.TempDir(), "config-root")
	configPath := filepath.Join(xdgConfigHome, "lazygh", "config.toml")
	actualErr := os.MkdirAll(filepath.Dir(configPath), 0o755)
	then_noError(t, actualErr)
	actualErr = os.WriteFile(configPath, []byte("[theme]\npreset = \"dark\"\n"), 0o644)
	then_noError(t, actualErr)
	t.Setenv("HOME", homeDirectory)
	t.Setenv("XDG_CONFIG_HOME", xdgConfigHome)

	actual, actualErr := LoadDefault()

	then_noError(t, actualErr)
	expected := Config{ThemePreset: theme.DarkPresetName}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected config %+v, actual %+v", expected, actual)
	}
}

func TestLoad_GivenMalformedTOML_WhenLoading_ThenItReturnsTheParseError(t *testing.T) {
	configPath := given_configFile(t, "[keymaps.pull_requests\nopen_detail = \"o\"\n")

	_, actualErr := when_loading(configPath)

	if actualErr == nil {
		t.Fatal("expected a parse error")
	}
}

func given_configFile(t *testing.T, contents string) string {
	t.Helper()

	configPath := filepath.Join(t.TempDir(), "config.toml")
	actualErr := os.WriteFile(configPath, []byte(contents), 0o644)
	then_noError(t, actualErr)
	return configPath
}

func when_loading(configPath string) (Config, error) {
	return Load(configPath)
}

func then_noError(t *testing.T, actualErr error) {
	t.Helper()

	if actualErr != nil {
		t.Fatalf("expected no error, actual %v", actualErr)
	}
}
