package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

const defaultBuildPlanFilename = "build-plan.json"

var errInvalidBuildPlan = errors.New("invalid build plan")

type buildPlan struct {
	Version      string `json:"version"`
	Revision     int    `json:"revision"`
	SourceCommit string `json:"source_commit"`
}

func buildPlanPath(repoDir string) string {
	return filepath.Join(repoDir, defaultBuildPlanFilename)
}

func validateBuildPlan(plan buildPlan) error {
	if !cloudflaredVersionPattern.MatchString(plan.Version) {
		err := fmt.Errorf("%w: invalid version %q", errInvalidBuildPlan, plan.Version)
		slog.Error("invalid build plan version", "err", err, "version", plan.Version)

		return err
	}

	if plan.Revision <= 0 {
		err := fmt.Errorf("%w: revision %d must be positive", errInvalidBuildPlan, plan.Revision)
		slog.Error("invalid build plan revision", "err", err, "revision", plan.Revision)

		return err
	}

	return validateGitCommit(plan.SourceCommit, "source commit")
}

func writeBuildPlan(path string, plan buildPlan) error {
	err := validateBuildPlan(plan)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		slog.Error("encode build plan failed", "err", err, "path", path)

		return fmt.Errorf("encode build plan %s: %w", path, err)
	}

	data = append(data, '\n')

	err = os.WriteFile(path, data, 0o600)
	if err != nil {
		slog.Error("write build plan failed", "err", err, "path", path)

		return fmt.Errorf("write build plan %s: %w", path, err)
	}

	return nil
}

func readBuildPlan(path string) (buildPlan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		slog.Error("read build plan failed", "err", err, "path", path)

		return buildPlan{}, fmt.Errorf("read build plan %s: %w", path, err)
	}

	var plan buildPlan

	err = json.Unmarshal(data, &plan)
	if err != nil {
		slog.Error("decode build plan failed", "err", err, "path", path)

		return buildPlan{}, fmt.Errorf("decode build plan %s: %w", path, err)
	}

	err = validateBuildPlan(plan)
	if err != nil {
		return buildPlan{}, err
	}

	return plan, nil
}

func applyBuildPlanIfNeeded(cmd command, cfg *config) error {
	if cmd != commandBuildPackages && cmd != commandPublish {
		return nil
	}

	if cfg.version != "" && cfg.revision > 0 && cfg.sourceCommit != "" {
		return nil
	}

	plan, err := readBuildPlan(buildPlanPath(cfg.repoDir))
	if err != nil {
		return err
	}

	if cfg.version == "" {
		cfg.version = plan.Version
	}

	if cfg.revision <= 0 {
		cfg.revision = plan.Revision
	}

	if cfg.sourceCommit == "" {
		cfg.sourceCommit = plan.SourceCommit
	}

	return nil
}
