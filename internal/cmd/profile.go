package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/charmbracelet/crush/internal/profile"
	"github.com/spf13/cobra"
)

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "Manage Floyd harness profiles",
	Long: `List, show, and switch between Floyd harness profiles.

A profile encodes the behavioral differences between former harness
binaries (floyd-ff-real, floyd-10x, etc.). All binaries are compiled
from identical source; the profile determines which data directory
to use and optional overrides.`,
}

var profileListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available profiles",
	RunE: func(cmd *cobra.Command, args []string) error {
		names, err := profile.ListAvailable()
		if err != nil {
			return fmt.Errorf("profile list: %w", err)
		}
		if len(names) == 0 {
			cmd.Println("No profiles found. Check ~/.floyd/profiles/")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tDATA DIR\tREPLACES BINARY")
		for _, name := range names {
			p, err := profile.LoadByName(name)
			if err != nil {
				fmt.Fprintf(w, "%s\t(error)\t?\n", name)
				continue
			}
			replaces := p.ReplacesBinary
			if replaces == "" {
				replaces = "-"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\n", p.Name, p.DataDir, replaces)
		}
		w.Flush()
		return nil
	},
}

var profileShowCmd = &cobra.Command{
	Use:   "show [profile-name]",
	Short: "Display profile configuration",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := profile.LoadByName(args[0])
		if err != nil {
			return err
		}

		fmt.Printf("Name:         %s\n", p.Name)
		fmt.Printf("Description:  %s\n", p.Description)
		fmt.Printf("Data Dir:     %s (%s)\n", p.DataDir, p.ResolvedDataDir())
		if p.ReplacesBinary != "" {
			fmt.Printf("Replaces:     %s\n", p.ReplacesBinary)
		}
		if p.ReplacesSizeBytes > 0 {
			fmt.Printf("Binary Size:  %d bytes\n", p.ReplacesSizeBytes)
		}
		if p.ReplacesBuildDate != "" {
			fmt.Printf("Build Date:   %s\n", p.ReplacesBuildDate)
		}
		if p.PermissionMode != "" {
			fmt.Printf("Permissions:  %s\n", p.PermissionMode)
		}
		if len(p.ModelShortcuts) > 0 {
			fmt.Printf("Model Shortcuts:\n")
			for k, v := range p.ModelShortcuts {
				fmt.Printf("  %s: %s\n", k, v)
			}
		}
		if p.DefaultModel != nil {
			fmt.Printf("Default Model: %s/%s\n", p.DefaultModel.Provider, p.DefaultModel.Model)
		}
		if p.Guardrails != nil {
			fmt.Printf("Guardrails:   configured\n")
		}
		if p.Context != nil {
			fmt.Printf("Context:      max_tokens=%d compaction=%.1f\n", p.Context.MaxTokens, p.Context.CompactionThreshold)
		}
		return nil
	},
}

func init() {
	profileCmd.AddCommand(profileListCmd, profileShowCmd)
}
