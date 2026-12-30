package templating

import (
	"html/template"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/krmckone/lk-site/internal/config"
	"github.com/krmckone/lk-site/internal/testutil"
	"github.com/krmckone/lk-site/internal/utils"
)

func NewTestRuntime(t *testing.T) utils.RuntimeConfig {
	return utils.RuntimeConfig{
		AssetsPath:  "test/assets",
		BuildPath:   testutil.BuildPath(t, utils.MakePath("test")),
		ConfigsPath: "test/configs",
	}
}

func TestTemplateSite(t *testing.T) {
	runtime := NewTestRuntime(t)
	if err := TemplateSite(runtime); err != nil {
		t.Fatalf("Error from TemplateSite: %s", err)
	}
	if _, err := os.Stat(filepath.Join(utils.MakePath(runtime.BuildPath), "post_0.html")); err != nil {
		t.Errorf("expected rendered page in configured build directory: %s", err)
	}
}

func TestSetupPageParams(t *testing.T) {
	runtime := NewTestRuntime(t)
	cases := []struct {
		componentFiles []string
		config         config.Config
		mainContent    string
		expect         map[string]interface{}
	}{
		{
			[]string{filepath.Join(utils.MakePath(runtime.AssetsPath), "components", "test_component.html")},
			config.Config{
				Env: config.EnvConfig{Params: config.Params{}},
				Template: config.TemplateConfig{
					Params: config.Params{
						"title": "Test Page",
					},
				},
			},
			"<h1>Test Page</h1>",
			map[string]interface{}{"title": "Test Page", "main_content": template.HTML("<h1>Test Page</h1>")},
		},
	}
	for _, c := range cases {
		actual, err := setupPageParams(runtime, c.componentFiles, c.config, c.mainContent)
		if err != nil {
			t.Errorf("Unexpected error: %s", err)
		}
		if !reflect.DeepEqual(actual, c.expect) {
			t.Errorf("Expected: %s, actual: %s", c.expect, actual)
		}
	}
}
