package policy

import (
	"os"
	"path/filepath"

	"go.uber.org/zap"
)

func LoadPoliciesFromDir(engine *Engine, dir string, logger *zap.Logger) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".rego" {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			logger.Warn("failed to read policy file", zap.String("path", path), zap.Error(err))
			return nil
		}

		name := filepath.Base(path)
		if err := engine.LoadPolicy(name, string(content)); err != nil {
			logger.Warn("failed to load policy", zap.String("name", name), zap.Error(err))
			return nil
		}

		logger.Info("loaded policy", zap.String("name", name), zap.String("path", path))
		return nil
	})
}
