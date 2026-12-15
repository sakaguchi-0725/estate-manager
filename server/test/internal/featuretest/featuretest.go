package featuretest

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/cucumber/godog"
)

func Run(t *testing.T, initialize func(sc *godog.ScenarioContext), features ...string) {
	t.Helper()

	paths := make([]string, len(features))
	for i, f := range features {
		paths[i] = filepath.Join(featuresDir(), f)
	}

	var (
		mu      sync.Mutex
		skipped []string
	)
	suite := godog.TestSuite{
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			initialize(sc)
			sc.StepContext().After(func(ctx context.Context, st *godog.Step, _ godog.StepResultStatus, err error) (context.Context, error) {
				if errors.Is(err, godog.ErrSkip) {
					mu.Lock()
					skipped = append(skipped, st.Text)
					mu.Unlock()
				}
				return ctx, err
			})
		},
		Options: &godog.Options{
			Format:   "progress",
			Paths:    paths,
			Strict:   true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("featuretest: シナリオが失敗しました")
	}
	if len(skipped) > 0 {
		t.Fatalf("featuretest: ステップはスキップできません: %v", skipped)
	}
}

func featuresDir() string {
	_, file, _, _ := runtime.Caller(0)
	repoRoot := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	return filepath.Clean(filepath.Join(repoRoot, "docs", "features"))
}
