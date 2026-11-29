package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/behaviorengineering/majordomo/pkg/platform/config"
	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Central-config utilities (emit CI Polypus router YAML)",
	}
	cmd.AddCommand(newConfigEmitPolypusCmd())
	return cmd
}

func newConfigEmitPolypusCmd() *cobra.Command {
	var configDir, outPath, jobsRaw string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "emit-polypus",
		Short: "Emit Polypus gateway YAML for CI from majordomo-central-config ai_providers",
		Long: `Reads job_configs and ai_providers from central config (same load path as poll)
and writes a minimal Polypus router file for in-runner CI. Model allow-lists are derived
from gateway-qualified provider model ids; secrets are env names only (never values).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			jobs := parseJobsList(jobsRaw)
			summary, err := config.WritePolypusConfig(configDir, outPath, jobs)
			if err != nil {
				return err
			}
			if asJSON {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(summary)
			}
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "Polypus CI config written to %s\n", outPath)
			fmt.Fprintf(w, "Backends: %s\n", strings.Join(summary.BackendIDs, ", "))
			fmt.Fprintf(w, "Allow models: %s\n", strings.Join(summary.AllowIDs, ", "))
			fmt.Fprintf(w, "Secrets (env names): %s\n", strings.Join(summary.Secrets, ", "))
			return nil
		},
	}
	cmd.Flags().StringVar(&configDir, "config-dir", "", "path to majordomo-central-config")
	cmd.Flags().StringVar(&outPath, "out", "", "output polypus.config.yaml path")
	cmd.Flags().StringVar(&jobsRaw, "jobs", "", "comma-separated job_configs keys (default: pr-review,context-digest)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print summary JSON to stdout instead of human lines")
	mustMarkFlagRequired(cmd, "config-dir")
	mustMarkFlagRequired(cmd, "out")
	return cmd
}

func parseJobsList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}
